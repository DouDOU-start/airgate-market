// Package cryptox 提供库存与 OAuth token 的 AES-256-GCM 信封加密。
package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const prefix = "enc:v1:"

// Cipher 使用固定主密钥和随机 nonce 加密敏感内容。
type Cipher struct {
	aead cipher.AEAD
}

// New 创建 AES-256-GCM 加密器。
func New(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, errors.New("加密密钥必须是 32 字节")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt 加密字符串并返回带版本前缀的密文。
func (c *Cipher) Encrypt(plain string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成加密 nonce: %w", err)
	}
	sealed := c.aead.Seal(nil, nonce, []byte(plain), nil)
	payload := append(nonce, sealed...)
	return prefix + base64.RawURLEncoding.EncodeToString(payload), nil
}

// Decrypt 解密 Encrypt 生成的密文。
func (c *Cipher) Decrypt(encoded string) (string, error) {
	if !strings.HasPrefix(encoded, prefix) {
		return "", errors.New("不支持的密文版本")
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(encoded, prefix))
	if err != nil {
		return "", errors.New("密文格式错误")
	}
	if len(payload) <= c.aead.NonceSize() {
		return "", errors.New("密文长度错误")
	}
	nonce, sealed := payload[:c.aead.NonceSize()], payload[c.aead.NonceSize():]
	plain, err := c.aead.Open(nil, nonce, sealed, nil)
	if err != nil {
		return "", errors.New("密文认证失败")
	}
	return string(plain), nil
}
