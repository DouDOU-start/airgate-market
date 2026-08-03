package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

const orderColumns = `
	id, order_no, user_sub, user_email, product_id, product_name,
	unit_price_units, quantity, amount_units, status, core_debit_id,
	core_refund_id, failure_reason, created_at, paid_at, delivered_at,
	cancelled_at, refunded_at`

// ReserveOrder 创建订单并以行锁预占库存，避免并发超卖。
func (s *Store) ReserveOrder(ctx context.Context, orderNo, userSub, userEmail string, productID int64, quantity int) (Order, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var productName string
	var unitPrice int64
	var enabled bool
	err = tx.QueryRowContext(ctx, `
		SELECT name, price_units, enabled FROM market_products WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, productID,
	).Scan(&productName, &unitPrice, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	if !enabled {
		return Order{}, ErrInvalidState
	}
	if quantity < 1 || quantity > 100 || unitPrice > (1<<63-1)/int64(quantity) {
		return Order{}, ErrInvalidState
	}
	amount := unitPrice * int64(quantity)

	var order Order
	err = tx.QueryRowContext(ctx, `
		INSERT INTO market_orders
			(order_no, user_sub, user_email, product_id, product_name,
			 unit_price_units, quantity, amount_units, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'reserved')
		RETURNING `+orderColumns,
		orderNo, userSub, userEmail, productID, productName, unitPrice, quantity, amount,
	).Scan(orderScanDest(&order)...)
	if err != nil {
		return Order{}, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM market_inventory_items
		WHERE product_id = $1 AND status = 'available'
		ORDER BY id
		FOR UPDATE SKIP LOCKED
		LIMIT $2`, productID, quantity)
	if err != nil {
		return Order{}, err
	}
	ids := make([]int64, 0, quantity)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return Order{}, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if len(ids) != quantity {
		return Order{}, ErrInsufficientStock
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_inventory_items
		SET status = 'reserved', order_id = $1, reserved_until = NOW() + INTERVAL '10 minutes', updated_at = NOW()
		WHERE id = ANY($2)`, order.ID, pq.Array(ids)); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return order, nil
}

// RecordDebit 在 Core 扣款成功后立即记录交易号，保证故障恢复时可追溯资金状态。
func (s *Store) RecordDebit(ctx context.Context, orderID int64, debitID string) (Order, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_orders
		SET status = 'paid', core_debit_id = $2, paid_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status = 'reserved'`, orderID, debitID)
	if err != nil {
		return Order{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		item, getErr := s.GetOrderByID(ctx, orderID)
		if getErr != nil {
			return Order{}, getErr
		}
		if item.Status == "paid" || item.Status == "delivered" {
			return item, nil
		}
		return Order{}, ErrInvalidState
	}
	return s.GetOrderByID(ctx, orderID)
}

// MarkDelivered 将已扣款订单及预占库存原子标记为已交付。
func (s *Store) MarkDelivered(ctx context.Context, orderID int64, debitID string) (Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM market_orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, ErrNotFound
		}
		return Order{}, err
	}
	if status == "delivered" {
		if err := tx.Commit(); err != nil {
			return Order{}, err
		}
		return s.GetOrderByID(ctx, orderID)
	}
	if status != "paid" {
		return Order{}, ErrInvalidState
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE market_inventory_items
		SET status = 'sold', sold_at = NOW(), reserved_until = NULL, updated_at = NOW()
		WHERE order_id = $1 AND status = 'reserved'`, orderID)
	if err != nil {
		return Order{}, err
	}
	affected, _ := result.RowsAffected()
	var quantity int
	if err := tx.QueryRowContext(ctx, `SELECT quantity FROM market_orders WHERE id = $1`, orderID).Scan(&quantity); err != nil {
		return Order{}, err
	}
	if affected != int64(quantity) {
		return Order{}, fmt.Errorf("预占库存数量异常: got %d want %d", affected, quantity)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_orders
		SET status = 'delivered', core_debit_id = $2, delivered_at = NOW(), updated_at = NOW()
		WHERE id = $1`, orderID, debitID); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return s.GetOrderByID(ctx, orderID)
}

// DiscardReservation 释放被 Core 明确拒绝扣款的库存，并删除未发生资金变动的临时订单。
func (s *Store) DiscardReservation(ctx context.Context, orderID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_inventory_items
		SET status = 'available', order_id = NULL, reserved_until = NULL, updated_at = NOW()
		WHERE order_id = $1 AND status = 'reserved'`, orderID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `
		DELETE FROM market_orders
		WHERE id = $1 AND status = 'reserved' AND core_debit_id = ''`, orderID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrInvalidState
	}
	return tx.Commit()
}

// CancelReservation 释放未扣款或扣款失败订单占用的库存。
func (s *Store) CancelReservation(ctx context.Context, orderID int64, reason string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_inventory_items
		SET status = 'available', order_id = NULL, reserved_until = NULL, updated_at = NOW()
		WHERE order_id = $1 AND status = 'reserved'`, orderID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_orders
		SET status = 'cancelled', failure_reason = $2, cancelled_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status = 'reserved'`, orderID, truncate(reason, 500)); err != nil {
		return err
	}
	return tx.Commit()
}

// MarkRefunded 标记补偿退款完成并释放预占库存。
func (s *Store) MarkRefunded(ctx context.Context, orderID int64, debitID, refundID, reason string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_inventory_items
		SET status = 'available', order_id = NULL, reserved_until = NULL, updated_at = NOW()
		WHERE order_id = $1 AND status = 'reserved'`, orderID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE market_orders
		SET status = 'refunded', core_debit_id = $2, core_refund_id = $3,
		    failure_reason = $4, refunded_at = NOW(), updated_at = NOW()
		WHERE id = $1`, orderID, debitID, refundID, truncate(reason, 500)); err != nil {
		return err
	}
	return tx.Commit()
}

// GetOrderByID 查询订单。
func (s *Store) GetOrderByID(ctx context.Context, id int64) (Order, error) {
	var item Order
	err := s.db.QueryRowContext(ctx, `SELECT `+orderColumns+` FROM market_orders WHERE id = $1`, id).
		Scan(orderScanDest(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return item, err
}

// GetUserOrder 查询指定用户自己的订单。
func (s *Store) GetUserOrder(ctx context.Context, userSub string, id int64) (Order, error) {
	var item Order
	err := s.db.QueryRowContext(ctx, `
		SELECT `+orderColumns+` FROM market_orders WHERE id = $1 AND user_sub = $2`, id, userSub,
	).Scan(orderScanDest(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return item, err
}

// ListOrders 查询用户最近的有效订单，不返回未发生资金变动的已取消记录。
func (s *Store) ListOrders(ctx context.Context, userSub string, limit int) ([]Order, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+orderColumns+` FROM market_orders
		WHERE user_sub = $1 AND status <> 'cancelled'
		ORDER BY id DESC LIMIT $2`, userSub, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Order, 0)
	for rows.Next() {
		var item Order
		if err := rows.Scan(orderScanDest(&item)...); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListOrdersPage 分页查询订单，并返回符合条件的订单总数。
func (s *Store) ListOrdersPage(ctx context.Context, userSub string, limit, offset int) ([]Order, int, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	query := `SELECT ` + orderColumns + ` FROM market_orders`
	args := []any{}
	countQuery := `SELECT COUNT(*) FROM market_orders`
	if userSub != "" {
		query += ` WHERE user_sub = $1`
		countQuery += ` WHERE user_sub = $1`
		args = append(args, userSub)
	}
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query += ` ORDER BY id DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Order, 0)
	for rows.Next() {
		var item Order
		if err := rows.Scan(orderScanDest(&item)...); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

// DeliveryCiphertexts 返回已交付订单的库存密文。
func (s *Store) DeliveryCiphertexts(ctx context.Context, orderID int64) ([]struct {
	ID      int64
	Payload string
}, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT i.id, i.payload_enc
		FROM market_inventory_items i
		JOIN market_orders o ON o.id = i.order_id
		WHERE i.order_id = $1 AND i.status = 'sold' AND o.status = 'delivered'
		ORDER BY i.id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]struct {
		ID      int64
		Payload string
	}, 0)
	for rows.Next() {
		var item struct {
			ID      int64
			Payload string
		}
		if err := rows.Scan(&item.ID, &item.Payload); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ReleaseExpiredReservations 清理长时间未完成的预占订单。
func (s *Store) ReleaseExpiredReservations(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT o.id
		FROM market_orders o
		WHERE o.status = 'reserved'
		  AND EXISTS (
			SELECT 1 FROM market_inventory_items i
			WHERE i.order_id = o.id AND i.status = 'reserved' AND i.reserved_until < $1
		  )
		FOR UPDATE OF o`, time.Now())
	if err != nil {
		return err
	}
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `
			UPDATE market_inventory_items SET status = 'available', order_id = NULL,
			reserved_until = NULL, updated_at = NOW()
			WHERE order_id = $1 AND status = 'reserved'`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE market_orders SET status = 'cancelled', failure_reason = '库存预占超时',
			cancelled_at = NOW(), updated_at = NOW()
			WHERE id = $1 AND status = 'reserved'`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func orderScanDest(item *Order) []any {
	return []any{
		&item.ID, &item.OrderNo, &item.UserSub, &item.UserEmail, &item.ProductID,
		&item.ProductName, &item.UnitPriceUnits, &item.Quantity, &item.AmountUnits,
		&item.Status, &item.CoreDebitID, &item.CoreRefundID, &item.FailureReason,
		&item.CreatedAt, &item.PaidAt, &item.DeliveredAt, &item.CancelledAt, &item.RefundedAt,
	}
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
