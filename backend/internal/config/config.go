package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是商城运行时配置。敏感项仅从环境变量加载，避免误提交到仓库。
type Config struct {
	Address             string
	DatabaseURL         string
	CoreURL             string
	OAuthClientID       string
	OAuthClientSecret   string
	OAuthRedirectURL    string
	EncryptionKey       []byte
	SessionTTL          time.Duration
	SessionCookieSecure bool
	AllowedOrigin       string
}

// Load 从环境变量加载并校验配置。
func Load() (Config, error) {
	port := env("PORT", "9520")
	host := env("HOST", "0.0.0.0")
	ttlHours, err := strconv.Atoi(env("SESSION_TTL_HOURS", "24"))
	if err != nil || ttlHours < 1 || ttlHours > 720 {
		return Config{}, errors.New("SESSION_TTL_HOURS 必须是 1 到 720 的整数")
	}
	secure, err := strconv.ParseBool(env("SESSION_COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, errors.New("SESSION_COOKIE_SECURE 必须是布尔值")
	}
	key, err := parseEncryptionKey(os.Getenv("ENCRYPTION_KEY"))
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Address:             host + ":" + port,
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		CoreURL:             strings.TrimRight(strings.TrimSpace(os.Getenv("CORE_URL")), "/"),
		OAuthClientID:       strings.TrimSpace(os.Getenv("OAUTH_CLIENT_ID")),
		OAuthClientSecret:   strings.TrimSpace(os.Getenv("OAUTH_CLIENT_SECRET")),
		OAuthRedirectURL:    strings.TrimSpace(os.Getenv("OAUTH_REDIRECT_URL")),
		EncryptionKey:       key,
		SessionTTL:          time.Duration(ttlHours) * time.Hour,
		SessionCookieSecure: secure,
		AllowedOrigin:       strings.TrimRight(strings.TrimSpace(os.Getenv("ALLOWED_ORIGIN")), "/"),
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
		"DATABASE_URL":        c.DatabaseURL,
		"CORE_URL":            c.CoreURL,
		"OAUTH_CLIENT_ID":     c.OAuthClientID,
		"OAUTH_CLIENT_SECRET": c.OAuthClientSecret,
		"OAUTH_REDIRECT_URL":  c.OAuthRedirectURL,
	}
	for name, value := range required {
		if value == "" {
			return fmt.Errorf("缺少环境变量 %s", name)
		}
	}
	for name, raw := range map[string]string{"CORE_URL": c.CoreURL, "OAUTH_REDIRECT_URL": c.OAuthRedirectURL, "ALLOWED_ORIGIN": c.AllowedOrigin} {
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s 必须是有效的 http/https URL", name)
		}
	}
	if len(c.EncryptionKey) != 32 {
		return errors.New("ENCRYPTION_KEY 解码后必须是 32 字节")
	}
	return nil
}

func parseEncryptionKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("缺少环境变量 ENCRYPTION_KEY")
	}
	key, err := hex.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, errors.New("ENCRYPTION_KEY 必须是 64 位十六进制字符串")
	}
	return key, nil
}

func env(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
