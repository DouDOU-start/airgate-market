package httpapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/coreclient"
	"github.com/DouDOU-start/airgate-market/internal/money"
	"github.com/DouDOU-start/airgate-market/internal/store"
)

type createOrderRequest struct {
	ProductID int64 `json:"product_id" binding:"required,min=1"`
	Quantity  int   `json:"quantity" binding:"required,min=1,max=100"`
}

func (s *Server) createOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "商品或数量不正确")
		return
	}
	current := mustSession(c)
	orderNo, err := newOrderNo()
	if err != nil {
		mapError(c, err)
		return
	}
	order, err := s.store.ReserveOrder(c.Request.Context(), orderNo, current.Session.UserSub,
		current.Session.Email, req.ProductID, req.Quantity)
	if err != nil {
		mapError(c, err)
		return
	}

	transaction, err := s.core.Debit(c.Request.Context(), current.AccessToken, order.OrderNo,
		money.Format(order.AmountUnits), fmt.Sprintf("购买 %s × %d", order.ProductName, order.Quantity))
	if err != nil {
		var cleanupErr error
		if shouldDiscardReservation(err) {
			cleanupErr = s.store.DiscardReservation(c.Request.Context(), order.ID)
		} else {
			cleanupErr = s.store.CancelReservation(c.Request.Context(), order.ID, err.Error())
		}
		if cleanupErr != nil {
			slog.Error("failed_order_cleanup_failed", "order_no", order.OrderNo, "error", cleanupErr)
		}
		mapError(c, err)
		return
	}
	if _, err := s.store.RecordDebit(c.Request.Context(), order.ID, transaction.TransactionID); err != nil {
		s.compensateOrder(c, current, order, transaction.TransactionID, err)
		return
	}
	order, err = s.store.MarkDelivered(c.Request.Context(), order.ID, transaction.TransactionID)
	if err != nil {
		s.compensateOrder(c, current, order, transaction.TransactionID, err)
		return
	}
	fillOrderMoney(&order)
	c.JSON(http.StatusCreated, order)
}

// shouldDiscardReservation 判断 Core 是否已明确拒绝扣款，此时不会发生资金变动。
func shouldDiscardReservation(err error) bool {
	var coreErr *coreclient.Error
	return errors.As(err, &coreErr) && coreErr.Status >= 400 && coreErr.Status < 500
}

func (s *Server) compensateOrder(c *gin.Context, current sessionContext, order store.Order, debitID string, cause error) {
	refund, refundErr := s.core.Refund(c.Request.Context(), current.AccessToken,
		order.OrderNo+"-compensation", debitID, money.Format(order.AmountUnits), "自动发货失败补偿")
	if refundErr != nil {
		mapError(c, fmt.Errorf("订单 %s 扣款后处理失败且自动退款失败: %v / %w", order.OrderNo, cause, refundErr))
		return
	}
	if err := s.store.MarkRefunded(c.Request.Context(), order.ID, debitID, refund.TransactionID, cause.Error()); err != nil {
		mapError(c, err)
		return
	}
	slog.Error("order_delivery_failed_refunded", "order_no", order.OrderNo, "error", cause)
	writeError(c, http.StatusInternalServerError, "delivery_failed_refunded", "自动交付失败，余额已退回")
}

func (s *Server) listMyOrders(c *gin.Context) {
	current := mustSession(c)
	items, err := s.store.ListOrders(c.Request.Context(), current.Session.UserSub, 100)
	if err != nil {
		mapError(c, err)
		return
	}
	fillOrdersMoney(items)
	c.JSON(http.StatusOK, items)
}

func (s *Server) getDelivery(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(c, http.StatusBadRequest, "invalid_id", "订单 ID 不正确")
		return
	}
	current := mustSession(c)
	order, err := s.store.GetUserOrder(c.Request.Context(), current.Session.UserSub, id)
	if err != nil {
		mapError(c, err)
		return
	}
	if order.Status != "delivered" {
		writeError(c, http.StatusConflict, "not_delivered", "订单尚未交付")
		return
	}
	encrypted, err := s.store.DeliveryCiphertexts(c.Request.Context(), order.ID)
	if err != nil {
		mapError(c, err)
		return
	}
	items := make([]store.DeliveryItem, 0, len(encrypted))
	for _, item := range encrypted {
		plain, err := s.cipher.Decrypt(item.Payload)
		if err != nil {
			mapError(c, err)
			return
		}
		items = append(items, store.DeliveryItem{ID: item.ID, Payload: plain})
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"order_no": order.OrderNo, "items": items})
}

func fillOrdersMoney(items []store.Order) {
	for i := range items {
		fillOrderMoney(&items[i])
	}
}

func fillOrderMoney(item *store.Order) {
	item.UnitPrice = money.Format(item.UnitPriceUnits)
	item.Amount = money.Format(item.AmountUnits)
}

func newOrderNo() (string, error) {
	suffix, err := randomToken(5)
	if err != nil {
		return "", err
	}
	return "MK" + time.Now().UTC().Format("20060102150405") + suffix, nil
}
