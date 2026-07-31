package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type createPaymentOrderRequest struct {
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	Method  string  `json:"method" binding:"required"`
	Subject string  `json:"subject" binding:"max=500"`
}

func (s *Server) paymentMethods(c *gin.Context) {
	current := mustSession(c)
	methods, err := s.core.PaymentMethods(c.Request.Context(), current.AccessToken)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, methods)
}

func (s *Server) createPaymentOrder(c *gin.Context) {
	var req createPaymentOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "充值金额或支付方式不正确")
		return
	}
	current := mustSession(c)
	order, err := s.core.CreatePaymentOrder(
		c.Request.Context(), current.AccessToken, req.Amount, strings.TrimSpace(req.Method),
		strings.TrimSpace(req.Subject), c.ClientIP(),
	)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

func (s *Server) listPaymentOrders(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_pagination", "充值订单分页参数不正确")
		return
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize <= 0 || pageSize > 100 {
		writeError(c, http.StatusBadRequest, "invalid_pagination", "充值订单分页参数不正确")
		return
	}
	current := mustSession(c)
	orders, err := s.core.PaymentOrders(c.Request.Context(), current.AccessToken, page, pageSize)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (s *Server) getPaymentOrder(c *gin.Context) {
	outTradeNo := strings.TrimSpace(c.Param("out_trade_no"))
	if outTradeNo == "" || len(outTradeNo) > 128 {
		writeError(c, http.StatusBadRequest, "invalid_order_no", "充值订单号不正确")
		return
	}
	current := mustSession(c)
	order, err := s.core.PaymentOrder(c.Request.Context(), current.AccessToken, outTradeNo)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}
