package httpapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/store"
)

const (
	oauthStateCookie    = "market_oauth_state"
	oauthVerifierCookie = "market_oauth_verifier"
)

func (s *Server) oauthLogin(c *gin.Context) {
	state, err := randomToken(24)
	if err != nil {
		mapError(c, err)
		return
	}
	verifier, err := randomToken(32)
	if err != nil {
		mapError(c, err)
		return
	}
	s.setTransientCookie(c, oauthStateCookie, state)
	s.setTransientCookie(c, oauthVerifierCookie, verifier)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	c.Redirect(http.StatusFound, s.core.AuthorizeURL(state, challenge))
}

func (s *Server) oauthCallback(c *gin.Context) {
	if protocolError := c.Query("error"); protocolError != "" {
		writeError(c, http.StatusUnauthorized, protocolError, "用户未完成授权")
		return
	}
	stateCookie, err := c.Cookie(oauthStateCookie)
	if err != nil || stateCookie == "" || stateCookie != c.Query("state") {
		writeError(c, http.StatusBadRequest, "invalid_state", "OAuth state 校验失败")
		return
	}
	verifier, err := c.Cookie(oauthVerifierCookie)
	if err != nil || verifier == "" || c.Query("code") == "" {
		writeError(c, http.StatusBadRequest, "invalid_callback", "OAuth 回调参数不完整")
		return
	}
	s.clearTransientCookies(c)

	token, err := s.core.ExchangeCode(c.Request.Context(), c.Query("code"), verifier)
	if err != nil {
		mapError(c, err)
		return
	}
	info, err := s.core.UserInfo(c.Request.Context(), token.AccessToken)
	if err != nil {
		mapError(c, err)
		return
	}
	accessTokenEnc, err := s.cipher.Encrypt(token.AccessToken)
	if err != nil {
		mapError(c, err)
		return
	}
	rawSession, err := randomToken(32)
	if err != nil {
		mapError(c, err)
		return
	}
	ttl := s.cfg.SessionTTL
	if token.ExpiresIn > 0 && time.Duration(token.ExpiresIn)*time.Second < ttl {
		ttl = time.Duration(token.ExpiresIn) * time.Second
	}
	role := info.Role
	if role == "" {
		role = "user"
	}
	_, err = s.store.CreateSession(c.Request.Context(), store.Session{
		TokenHash:      hashToken(rawSession),
		UserSub:        info.Sub,
		Email:          info.Email,
		Name:           info.Name,
		Role:           role,
		AccessTokenEnc: accessTokenEnc,
		ExpiresAt:      time.Now().Add(ttl),
	})
	if err != nil {
		mapError(c, err)
		return
	}
	s.setSessionCookie(c, rawSession, ttl)
	c.Redirect(http.StatusFound, "/")
}

func (s *Server) me(c *gin.Context) {
	current := mustSession(c)
	wallet, err := s.core.Wallet(c.Request.Context(), current.AccessToken)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"sub":     current.Session.UserSub,
		"email":   current.Session.Email,
		"name":    current.Session.Name,
		"role":    current.Session.Role,
		"balance": wallet.Balance,
	})
}

func (s *Server) wallet(c *gin.Context) {
	current := mustSession(c)
	wallet, err := s.core.Wallet(c.Request.Context(), current.AccessToken)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, wallet)
}

func (s *Server) walletHistory(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_pagination", "余额明细分页参数不正确")
		return
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize <= 0 || pageSize > 100 {
		writeError(c, http.StatusBadRequest, "invalid_pagination", "余额明细分页参数不正确")
		return
	}
	current := mustSession(c)
	result, err := s.core.WalletHistory(c.Request.Context(), current.AccessToken, page, pageSize)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) logout(c *gin.Context) {
	raw, _ := c.Cookie(sessionCookieName)
	if raw != "" {
		_ = s.store.DeleteSession(c.Request.Context(), hashToken(raw))
	}
	s.clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

func (s *Server) setSessionCookie(c *gin.Context, value string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, value, int(ttl.Seconds()), "/", "", s.cfg.SessionCookieSecure, true)
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", s.cfg.SessionCookieSecure, true)
}

func (s *Server) setTransientCookie(c *gin.Context, name, value string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, 600, "/api/v1/auth", "", s.cfg.SessionCookieSecure, true)
}

func (s *Server) clearTransientCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oauthStateCookie, "", -1, "/api/v1/auth", "", s.cfg.SessionCookieSecure, true)
	c.SetCookie(oauthVerifierCookie, "", -1, "/api/v1/auth", "", s.cfg.SessionCookieSecure, true)
}

func randomToken(byteLength int) (string, error) {
	buf := make([]byte, byteLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
