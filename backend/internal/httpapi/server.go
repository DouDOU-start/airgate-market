// Package httpapi 提供 AirGate Market 的 HTTP API 与 SPA 服务。
package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/config"
	"github.com/DouDOU-start/airgate-market/internal/coreclient"
	"github.com/DouDOU-start/airgate-market/internal/cryptox"
	"github.com/DouDOU-start/airgate-market/internal/store"
	marketweb "github.com/DouDOU-start/airgate-market/internal/web"
)

const sessionCookieName = "market_session"

type sessionContext struct {
	Session     store.Session
	AccessToken string
}

// Server 是 Market HTTP 服务。
type Server struct {
	cfg    config.Config
	store  *store.Store
	cipher *cryptox.Cipher
	core   *coreclient.Client
	engine *gin.Engine
}

// New 创建并注册全部路由。
func New(cfg config.Config, dataStore *store.Store, cipher *cryptox.Cipher, core *coreclient.Client) (*Server, error) {
	s := &Server{cfg: cfg, store: dataStore, cipher: cipher, core: core}
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(), s.cors(), s.originGuard())
	s.engine = r
	s.registerRoutes()
	if err := s.registerWeb(); err != nil {
		return nil, err
	}
	return s, nil
}

// Handler 返回标准 HTTP Handler。
func (s *Server) Handler() http.Handler { return s.engine }

func (s *Server) registerRoutes() {
	r := s.engine
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.GET("/site-settings", s.getSiteSettings)
	api.GET("/categories", s.listCategories)
	api.GET("/products", s.listProducts)
	api.GET("/product-images/:filename", s.getProductImage)
	api.GET("/auth/login", s.oauthLogin)
	api.GET("/auth/callback", s.oauthCallback)

	account := api.Group("")
	account.Use(s.requireSession())
	{
		account.GET("/auth/me", s.me)
		account.POST("/auth/logout", s.logout)
		account.GET("/wallet", s.wallet)
		account.GET("/wallet/history", s.walletHistory)
		account.GET("/payment/methods", s.paymentMethods)
		account.POST("/payment/orders", s.createPaymentOrder)
		account.GET("/payment/orders", s.listPaymentOrders)
		account.GET("/payment/orders/:out_trade_no", s.getPaymentOrder)
		account.POST("/orders", s.createOrder)
		account.GET("/orders", s.listMyOrders)
		account.GET("/orders/:id/delivery", s.getDelivery)
	}

	admin := api.Group("/admin")
	admin.Use(s.requireSession(), s.requireAdmin())
	{
		admin.PUT("/site-settings", s.updateSiteSettings)
		admin.GET("/categories", s.listAdminCategories)
		admin.POST("/categories", s.createCategory)
		admin.PUT("/categories/:id", s.updateCategory)
		admin.DELETE("/categories/:id", s.deleteCategory)
		admin.GET("/products", s.listAdminProducts)
		admin.POST("/products", s.createProduct)
		admin.PUT("/products/:id", s.updateProduct)
		admin.PUT("/products/:id/enabled", s.setProductEnabled)
		admin.DELETE("/products/:id", s.deleteProduct)
		admin.POST("/product-images", s.uploadProductImage)
		admin.DELETE("/product-images/:filename", s.deleteProductImage)
		admin.GET("/products/:id/inventory", s.listInventory)
		admin.POST("/products/:id/inventory", s.addInventory)
		admin.DELETE("/products/:id/inventory/:item_id", s.deleteInventory)
		admin.POST("/products/:id/inventory/:item_id/write-off", s.writeOffInventory)
		admin.POST("/products/:id/inventory/:item_id/restore", s.restoreInventory)
		admin.GET("/orders", s.listAdminOrders)
		admin.GET("/orders/:id/delivery", s.getAdminDelivery)
		admin.POST("/orders/:id/refund", s.refundAdminOrder)
	}
}

func (s *Server) registerWeb() error {
	dist, err := marketweb.Dist()
	if err != nil {
		return err
	}
	httpFS := http.FS(dist)
	s.engine.GET("/assets/*filepath", gin.WrapH(http.FileServer(httpFS)))
	s.engine.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			writeError(c, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		body, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			writeError(c, http.StatusInternalServerError, "web_unavailable", "前端资源不可用")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", body)
	})
	return nil
}

func (s *Server) requireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := c.Cookie(sessionCookieName)
		if err != nil || raw == "" {
			writeError(c, http.StatusUnauthorized, "unauthorized", "请先登录")
			c.Abort()
			return
		}
		hash := hashToken(raw)
		session, err := s.store.FindSession(c.Request.Context(), hash)
		if err != nil {
			s.clearSessionCookie(c)
			writeError(c, http.StatusUnauthorized, "unauthorized", "登录已过期")
			c.Abort()
			return
		}
		accessToken, err := s.cipher.Decrypt(session.AccessTokenEnc)
		if err != nil {
			slog.Error("session_token_decrypt_failed", "session_id", session.ID, "error", err)
			writeError(c, http.StatusUnauthorized, "unauthorized", "登录状态无效")
			c.Abort()
			return
		}
		c.Set("market_session", sessionContext{Session: session, AccessToken: accessToken})
		c.Next()
	}
}

func (s *Server) requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		current := mustSession(c)
		if current.Session.Role != "admin" {
			writeError(c, http.StatusForbidden, "forbidden", "需要管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

func mustSession(c *gin.Context) sessionContext {
	value, _ := c.Get("market_session")
	return value.(sessionContext)
}

func (s *Server) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if s.cfg.AllowedOrigin != "" && origin == s.cfg.AllowedOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// originGuard 对 cookie 鉴权的写操作执行同源校验，降低 CSRF 风险。
func (s *Server) originGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}
		origin := strings.TrimRight(c.GetHeader("Origin"), "/")
		if origin != "" && s.cfg.AllowedOrigin != "" && origin != s.cfg.AllowedOrigin {
			writeError(c, http.StatusForbidden, "origin_rejected", "请求来源不受信任")
			c.Abort()
			return
		}
		c.Next()
	}
}

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		slog.Info("http_request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(started).Milliseconds(),
		)
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": code, "message": message})
}

func mapError(c *gin.Context, err error) {
	var coreErr *coreclient.Error
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, store.ErrAlreadyExists):
		writeError(c, http.StatusConflict, "already_exists", err.Error())
	case errors.Is(err, store.ErrInvalidCategory):
		writeError(c, http.StatusBadRequest, "invalid_category", err.Error())
	case errors.Is(err, store.ErrInsufficientStock):
		writeError(c, http.StatusConflict, "insufficient_stock", err.Error())
	case errors.Is(err, store.ErrInvalidState):
		writeError(c, http.StatusConflict, "invalid_state", err.Error())
	case errors.As(err, &coreErr):
		status := coreErr.Status
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		writeError(c, status, coreErr.Code, coreErr.Error())
	default:
		slog.Error("request_failed", "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
	}
}

// CleanupLoop 定期清理过期会话与未支付库存预占。
func (s *Server) CleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.store.DeleteExpiredSessions(ctx); err != nil {
				slog.Error("expired_session_cleanup_failed", "error", err)
			}
			if err := s.store.ReleaseExpiredReservations(ctx); err != nil {
				slog.Error("reservation_cleanup_failed", "error", err)
			}
		}
	}
}
