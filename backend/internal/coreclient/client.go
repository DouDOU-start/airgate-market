// Package coreclient 封装 Market 对 AirGate Core OAuth 与钱包协议的调用。
package coreclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Error 是 Core 返回的可分类协议错误。
type Error struct {
	Status      int
	Code        string
	Description string
}

func (e *Error) Error() string {
	if e.Description != "" {
		return e.Description
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("Core 请求失败: HTTP %d", e.Status)
}

// Client 是 AirGate Core HTTP 客户端。
type Client struct {
	baseURL      string
	clientID     string
	clientSecret string
	redirectURL  string
	http         *http.Client
}

// New 创建 Core 客户端。
func New(baseURL, clientID, clientSecret, redirectURL string) *Client {
	return &Client{
		baseURL:      strings.TrimRight(baseURL, "/"),
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		http: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// AuthorizeURL 构造 Core 授权页 URL。
func (c *Client) AuthorizeURL(state, challenge string) string {
	query := url.Values{}
	query.Set("client_id", c.clientID)
	query.Set("redirect_uri", c.redirectURL)
	query.Set("scope", "profile wallet.read wallet.debit wallet.refund")
	query.Set("state", state)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	return c.baseURL + "/oauth/authorize?" + query.Encode()
}

// Token 是授权码兑换结果。
type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// ExchangeCode 使用 client secret 与 PKCE verifier 兑换 access token。
func (c *Client) ExchangeCode(ctx context.Context, code, verifier string) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", c.redirectURL)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var result Token
	if err := c.doJSON(req, &result); err != nil {
		return Token{}, err
	}
	if result.AccessToken == "" {
		return Token{}, errors.New("Core 未返回 access_token")
	}
	return result, nil
}

// UserInfo 是 Core userinfo 扩展响应。
type UserInfo struct {
	Sub     string `json:"sub"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Balance string `json:"balance"`
}

// UserInfo 查询当前 Core 用户身份。
func (c *Client) UserInfo(ctx context.Context, accessToken string) (UserInfo, error) {
	req, err := c.bearerRequest(ctx, http.MethodGet, "/oauth/userinfo", accessToken, nil)
	if err != nil {
		return UserInfo{}, err
	}
	var result UserInfo
	if err := c.doJSON(req, &result); err != nil {
		return UserInfo{}, err
	}
	return result, nil
}

// Wallet 是 Core 当前余额。
type Wallet struct {
	Balance string `json:"balance"`
}

// Wallet 查询当前用户平台余额。
func (c *Client) Wallet(ctx context.Context, accessToken string) (Wallet, error) {
	req, err := c.bearerRequest(ctx, http.MethodGet, "/oauth/wallet", accessToken, nil)
	if err != nil {
		return Wallet{}, err
	}
	var result Wallet
	if err := c.doJSON(req, &result); err != nil {
		return Wallet{}, err
	}
	return result, nil
}

// Transaction 是 Core 钱包变更结果。
type Transaction struct {
	TransactionID string `json:"transaction_id"`
	Balance       string `json:"balance"`
	Idempotent    bool   `json:"idempotent"`
}

type debitRequest struct {
	ExternalOrderNo string `json:"external_order_no"`
	Amount          string `json:"amount"`
	Subject         string `json:"subject"`
}

// Debit 原子扣减余额。
func (c *Client) Debit(ctx context.Context, accessToken, orderNo, amount, subject string) (Transaction, error) {
	return c.transaction(ctx, "/oauth/wallet/debits", accessToken, debitRequest{
		ExternalOrderNo: orderNo,
		Amount:          amount,
		Subject:         subject,
	})
}

type refundRequest struct {
	ExternalRefundNo   string `json:"external_refund_no"`
	RelatedTransaction string `json:"related_transaction_id"`
	Amount             string `json:"amount"`
	Reason             string `json:"reason"`
}

// Refund 退还指定原扣款，可用于发货失败补偿。
func (c *Client) Refund(ctx context.Context, accessToken, refundNo, relatedTransaction, amount, reason string) (Transaction, error) {
	return c.transaction(ctx, "/oauth/wallet/refunds", accessToken, refundRequest{
		ExternalRefundNo:   refundNo,
		RelatedTransaction: relatedTransaction,
		Amount:             amount,
		Reason:             reason,
	})
}

func (c *Client) transaction(ctx context.Context, path, accessToken string, payload any) (Transaction, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Transaction{}, err
	}
	req, err := c.bearerRequest(ctx, http.MethodPost, path, accessToken, bytes.NewReader(body))
	if err != nil {
		return Transaction{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	var result Transaction
	if err := c.doJSON(req, &result); err != nil {
		return Transaction{}, err
	}
	return result, nil
}

func (c *Client) bearerRequest(ctx context.Context, method, path, token string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

func (c *Client) doJSON(req *http.Request, target any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var protocolErr struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &protocolErr)
		return &Error{Status: resp.StatusCode, Code: protocolErr.Error, Description: protocolErr.ErrorDescription}
	}
	if target == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("解析 Core 响应: %w", err)
	}
	return nil
}
