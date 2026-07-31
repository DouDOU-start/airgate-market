package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const testEncryptionKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestLoadYAMLAndEnvironmentOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := []byte(`
server:
  host: 127.0.0.1
  port: 9520
  mode: debug
database:
  url: postgres://yaml
core:
  url: http://core-yaml:9517/
  authorize_url: http://core-web-yaml:3000/
oauth:
  client_id: ac_yaml
  client_secret: acs_yaml
  redirect_url: http://localhost:5174/api/v1/auth/callback
security:
  encryption_key: ` + testEncryptionKey + `
session:
  ttl_hours: 12
  cookie_secure: false
cors:
  allowed_origin: http://localhost:5174/
storage:
  product_image_dir: yaml-images
`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("PORT", "9620")
	t.Setenv("CORE_URL", "http://core-env:9517/")
	t.Setenv("CORE_AUTHORIZE_URL", "http://core-web-env:3000/")
	t.Setenv("SESSION_COOKIE_SECURE", "true")
	t.Setenv("PRODUCT_IMAGE_DIR", "env-images")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() 失败: %v", err)
	}
	if cfg.Address != "127.0.0.1:9620" {
		t.Fatalf("Address = %q", cfg.Address)
	}
	if cfg.CoreURL != "http://core-env:9517" {
		t.Fatalf("CoreURL = %q", cfg.CoreURL)
	}
	if cfg.CoreAuthorizeURL != "http://core-web-env:3000" {
		t.Fatalf("CoreAuthorizeURL = %q", cfg.CoreAuthorizeURL)
	}
	if cfg.DatabaseURL != "postgres://yaml" || cfg.SessionTTL != 12*time.Hour {
		t.Fatalf("YAML 配置未正确加载: %+v", cfg)
	}
	if !cfg.SessionCookieSecure || cfg.AllowedOrigin != "http://localhost:5174" {
		t.Fatalf("覆盖或归一化结果错误: %+v", cfg)
	}
	if cfg.ProductImageDir != "env-images" {
		t.Fatalf("商品图片目录覆盖错误: %q", cfg.ProductImageDir)
	}
}

func TestLoadWithoutFileUsesEnvironment(t *testing.T) {
	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.yaml"))
	t.Setenv("DATABASE_URL", "postgres://env")
	t.Setenv("CORE_URL", "https://core.example.com")
	t.Setenv("OAUTH_CLIENT_ID", "ac_env")
	t.Setenv("OAUTH_CLIENT_SECRET", "acs_env")
	t.Setenv("OAUTH_REDIRECT_URL", "https://market.example.com/api/v1/auth/callback")
	t.Setenv("ENCRYPTION_KEY", testEncryptionKey)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() 失败: %v", err)
	}
	if cfg.Address != "0.0.0.0:9520" || cfg.AllowedOrigin != "https://market.example.com" {
		t.Fatalf("默认值或来源推导错误: %+v", cfg)
	}
	if cfg.CoreAuthorizeURL != cfg.CoreURL {
		t.Fatalf("未配置授权页地址时应回退到 CoreURL: %+v", cfg)
	}
	if cfg.ProductImageDir != defaultProductImageDir {
		t.Fatalf("默认商品图片目录错误: %q", cfg.ProductImageDir)
	}
}

func TestLoadRejectsInvalidEnvironment(t *testing.T) {
	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.yaml"))
	t.Setenv("PORT", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("非法 PORT 应返回错误")
	}
}
