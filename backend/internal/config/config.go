// Package config 提供 Market 配置管理（YAML 文件 + 环境变量覆盖）。
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultHost            = "0.0.0.0"
	defaultPort            = 9520
	defaultMode            = "debug"
	defaultSessionTTLHours = 24
	defaultProductImageDir = "data/product-images"
)

// Config 是校验并归一化后的商城运行时配置。
type Config struct {
	Address             string
	Mode                string
	DatabaseURL         string
	CoreURL             string
	CoreAuthorizeURL    string
	OAuthClientID       string
	OAuthClientSecret   string
	OAuthRedirectURL    string
	EncryptionKey       []byte
	SessionTTL          time.Duration
	SessionCookieSecure bool
	AllowedOrigin       string
	ProductImageDir     string
}

// FileConfig 对应 config.yaml 的配置结构。
type FileConfig struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Core     CoreConfig     `yaml:"core"`
	OAuth    OAuthConfig    `yaml:"oauth"`
	Security SecurityConfig `yaml:"security"`
	Session  SessionConfig  `yaml:"session"`
	CORS     CORSConfig     `yaml:"cors"`
	Storage  StorageConfig  `yaml:"storage"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	URL string `yaml:"url"`
}

type CoreConfig struct {
	URL          string `yaml:"url"`
	AuthorizeURL string `yaml:"authorize_url"`
}

type OAuthConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

type SecurityConfig struct {
	EncryptionKey string `yaml:"encryption_key"`
}

type SessionConfig struct {
	TTLHours     int  `yaml:"ttl_hours"`
	CookieSecure bool `yaml:"cookie_secure"`
}

type CORSConfig struct {
	AllowedOrigin string `yaml:"allowed_origin"`
}

type StorageConfig struct {
	ProductImageDir string `yaml:"product_image_dir"`
}

// Load 从 config.yaml 加载配置，再使用环境变量覆盖同名运行项。
// 配置文件不存在时不报错，以支持 Docker 仅通过环境变量启动。
func Load() (Config, error) {
	fileCfg := FileConfig{
		Server:  ServerConfig{Host: defaultHost, Port: defaultPort, Mode: defaultMode},
		Session: SessionConfig{TTLHours: defaultSessionTTLHours},
	}

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if !os.IsNotExist(err) {
			return Config{}, fmt.Errorf("读取配置文件失败: %w", err)
		}
	} else if err := yaml.Unmarshal(data, &fileCfg); err != nil {
		return Config{}, fmt.Errorf("解析配置文件失败: %w", err)
	}

	applyDefaults(&fileCfg)
	if err := applyEnvOverrides(&fileCfg); err != nil {
		return Config{}, err
	}
	return normalize(fileCfg)
}

// ConfigPath 返回配置文件路径，默认读取当前工作目录下的 config.yaml。
func ConfigPath() string {
	if value := strings.TrimSpace(os.Getenv("CONFIG_PATH")); value != "" {
		return value
	}
	return "config.yaml"
}

func applyDefaults(cfg *FileConfig) {
	if strings.TrimSpace(cfg.Server.Host) == "" {
		cfg.Server.Host = defaultHost
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = defaultPort
	}
	if strings.TrimSpace(cfg.Server.Mode) == "" {
		cfg.Server.Mode = defaultMode
	}
	if cfg.Session.TTLHours == 0 {
		cfg.Session.TTLHours = defaultSessionTTLHours
	}
	if strings.TrimSpace(cfg.Storage.ProductImageDir) == "" {
		cfg.Storage.ProductImageDir = defaultProductImageDir
	}
}

func applyEnvOverrides(cfg *FileConfig) error {
	envString("HOST", &cfg.Server.Host)
	if err := envInt("PORT", &cfg.Server.Port); err != nil {
		return err
	}
	envString("GIN_MODE", &cfg.Server.Mode)
	envString("DATABASE_URL", &cfg.Database.URL)
	envString("CORE_URL", &cfg.Core.URL)
	envString("CORE_AUTHORIZE_URL", &cfg.Core.AuthorizeURL)
	envString("OAUTH_CLIENT_ID", &cfg.OAuth.ClientID)
	envString("OAUTH_CLIENT_SECRET", &cfg.OAuth.ClientSecret)
	envString("OAUTH_REDIRECT_URL", &cfg.OAuth.RedirectURL)
	envString("ENCRYPTION_KEY", &cfg.Security.EncryptionKey)
	if err := envInt("SESSION_TTL_HOURS", &cfg.Session.TTLHours); err != nil {
		return err
	}
	if err := envBool("SESSION_COOKIE_SECURE", &cfg.Session.CookieSecure); err != nil {
		return err
	}
	envString("ALLOWED_ORIGIN", &cfg.CORS.AllowedOrigin)
	envString("PRODUCT_IMAGE_DIR", &cfg.Storage.ProductImageDir)
	return nil
}

func normalize(fileCfg FileConfig) (Config, error) {
	fileCfg.Server.Host = strings.TrimSpace(fileCfg.Server.Host)
	fileCfg.Server.Mode = strings.TrimSpace(fileCfg.Server.Mode)
	fileCfg.Database.URL = strings.TrimSpace(fileCfg.Database.URL)
	fileCfg.Core.URL = strings.TrimRight(strings.TrimSpace(fileCfg.Core.URL), "/")
	fileCfg.Core.AuthorizeURL = strings.TrimRight(strings.TrimSpace(fileCfg.Core.AuthorizeURL), "/")
	if fileCfg.Core.AuthorizeURL == "" {
		fileCfg.Core.AuthorizeURL = fileCfg.Core.URL
	}
	fileCfg.OAuth.ClientID = strings.TrimSpace(fileCfg.OAuth.ClientID)
	fileCfg.OAuth.ClientSecret = strings.TrimSpace(fileCfg.OAuth.ClientSecret)
	fileCfg.OAuth.RedirectURL = strings.TrimSpace(fileCfg.OAuth.RedirectURL)
	fileCfg.CORS.AllowedOrigin = strings.TrimRight(strings.TrimSpace(fileCfg.CORS.AllowedOrigin), "/")
	fileCfg.Storage.ProductImageDir = filepath.Clean(strings.TrimSpace(fileCfg.Storage.ProductImageDir))

	if fileCfg.Server.Port < 1 || fileCfg.Server.Port > 65535 {
		return Config{}, errors.New("server.port（或 PORT）必须是 1 到 65535 的整数")
	}
	if fileCfg.Server.Mode != "debug" && fileCfg.Server.Mode != "release" && fileCfg.Server.Mode != "test" {
		return Config{}, errors.New("server.mode（或 GIN_MODE）必须是 debug、release 或 test")
	}
	if fileCfg.Session.TTLHours < 1 || fileCfg.Session.TTLHours > 720 {
		return Config{}, errors.New("session.ttl_hours（或 SESSION_TTL_HOURS）必须是 1 到 720 的整数")
	}

	key, err := parseEncryptionKey(fileCfg.Security.EncryptionKey)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Address:             fileCfg.Server.Host + ":" + strconv.Itoa(fileCfg.Server.Port),
		Mode:                fileCfg.Server.Mode,
		DatabaseURL:         fileCfg.Database.URL,
		CoreURL:             fileCfg.Core.URL,
		CoreAuthorizeURL:    fileCfg.Core.AuthorizeURL,
		OAuthClientID:       fileCfg.OAuth.ClientID,
		OAuthClientSecret:   fileCfg.OAuth.ClientSecret,
		OAuthRedirectURL:    fileCfg.OAuth.RedirectURL,
		EncryptionKey:       key,
		SessionTTL:          time.Duration(fileCfg.Session.TTLHours) * time.Hour,
		SessionCookieSecure: fileCfg.Session.CookieSecure,
		AllowedOrigin:       fileCfg.CORS.AllowedOrigin,
		ProductImageDir:     fileCfg.Storage.ProductImageDir,
	}
	if cfg.AllowedOrigin == "" {
		if redirect, parseErr := url.Parse(cfg.OAuthRedirectURL); parseErr == nil && redirect.Scheme != "" && redirect.Host != "" {
			cfg.AllowedOrigin = redirect.Scheme + "://" + redirect.Host
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 校验启动所需的最小配置。
func (c Config) Validate() error {
	required := map[string]string{
		"database.url（或 DATABASE_URL）":               c.DatabaseURL,
		"core.url（或 CORE_URL）":                       c.CoreURL,
		"oauth.client_id（或 OAUTH_CLIENT_ID）":         c.OAuthClientID,
		"oauth.client_secret（或 OAUTH_CLIENT_SECRET）": c.OAuthClientSecret,
		"oauth.redirect_url（或 OAUTH_REDIRECT_URL）":   c.OAuthRedirectURL,
	}
	for name, value := range required {
		if value == "" {
			return fmt.Errorf("缺少配置 %s", name)
		}
	}
	for name, raw := range map[string]string{
		"core.url（或 CORE_URL）":                     c.CoreURL,
		"core.authorize_url（或 CORE_AUTHORIZE_URL）": c.CoreAuthorizeURL,
		"oauth.redirect_url（或 OAUTH_REDIRECT_URL）": c.OAuthRedirectURL,
		"cors.allowed_origin（或 ALLOWED_ORIGIN）":    c.AllowedOrigin,
	} {
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s 必须是有效的 http/https URL", name)
		}
	}
	if len(c.EncryptionKey) != 32 {
		return errors.New("security.encryption_key（或 ENCRYPTION_KEY）解码后必须是 32 字节")
	}
	if c.ProductImageDir == "" || c.ProductImageDir == "." {
		return errors.New("storage.product_image_dir（或 PRODUCT_IMAGE_DIR）必须是独立的图片目录")
	}
	return nil
}

func parseEncryptionKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("缺少配置 security.encryption_key（或 ENCRYPTION_KEY）")
	}
	key, err := hex.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, errors.New("security.encryption_key（或 ENCRYPTION_KEY）必须是 64 位十六进制字符串")
	}
	return key, nil
}

func envString(name string, dst *string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*dst = value
	}
}

func envInt(name string, dst *int) error {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("环境变量 %s 必须是整数", name)
	}
	*dst = parsed
	return nil
}

func envBool(name string, dst *bool) error {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fmt.Errorf("环境变量 %s 必须是布尔值", name)
	}
	*dst = parsed
	return nil
}
