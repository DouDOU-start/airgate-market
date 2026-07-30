package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

const productSelect = `
	SELECT p.id, p.slug, p.name, p.description, p.price_units, p.enabled, p.sort_order,
	       COUNT(i.id) FILTER (WHERE i.status = 'available')::int AS stock,
	       p.created_at, p.updated_at
	FROM market_products p
	LEFT JOIN market_inventory_items i ON i.product_id = p.id`

// ListProducts 查询商品及实时可用库存。includeDisabled 仅供管理员使用。
func (s *Store) ListProducts(ctx context.Context, includeDisabled bool) ([]Product, error) {
	query := productSelect
	if !includeDisabled {
		query += ` WHERE p.enabled = TRUE`
	}
	query += ` GROUP BY p.id ORDER BY p.sort_order ASC, p.id DESC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Product, 0)
	for rows.Next() {
		item, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetProduct 查询单个商品。
func (s *Store) GetProduct(ctx context.Context, id int64) (Product, error) {
	row := s.db.QueryRowContext(ctx, productSelect+`
		WHERE p.id = $1
		GROUP BY p.id`, id)
	item, err := scanProduct(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	return item, err
}

// CreateProduct 创建商品。
func (s *Store) CreateProduct(ctx context.Context, m ProductMutation) (Product, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO market_products (slug, name, description, price_units, enabled, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`, m.Slug, m.Name, m.Description, m.PriceUnits, m.Enabled, m.SortOrder,
	).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, fmt.Errorf("商品标识已存在: %w", err)
		}
		return Product{}, err
	}
	return s.GetProduct(ctx, id)
}

// UpdateProduct 更新商品。
func (s *Store) UpdateProduct(ctx context.Context, id int64, m ProductMutation) (Product, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_products
		SET slug = $2, name = $3, description = $4, price_units = $5,
		    enabled = $6, sort_order = $7, updated_at = NOW()
		WHERE id = $1`, id, m.Slug, m.Name, m.Description, m.PriceUnits, m.Enabled, m.SortOrder)
	if err != nil {
		return Product{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return Product{}, ErrNotFound
	}
	return s.GetProduct(ctx, id)
}

// DisableProduct 软下架商品，保留历史订单关联。
func (s *Store) DisableProduct(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_products SET enabled = FALSE, updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// AddInventory 批量插入已加密的库存内容。
func (s *Store) AddInventory(ctx context.Context, productID int64, encryptedPayloads []string) (int, error) {
	if len(encryptedPayloads) == 0 {
		return 0, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var lockedID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM market_products WHERE id = $1 FOR UPDATE`, productID).Scan(&lockedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO market_inventory_items (product_id, payload_enc) VALUES ($1, $2)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	for _, payload := range encryptedPayloads {
		if _, err := stmt.ExecContext(ctx, productID, payload); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(encryptedPayloads), nil
}

type productScanner interface {
	Scan(...any) error
}

func scanProduct(scanner productScanner) (Product, error) {
	var item Product
	err := scanner.Scan(&item.ID, &item.Slug, &item.Name, &item.Description, &item.PriceUnits,
		&item.Enabled, &item.SortOrder, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == "23505"
}

// NormalizeSlug 生成稳定的 URL 标识，仅允许小写字母、数字和连字符。
func NormalizeSlug(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	lastDash := false
	for _, ch := range raw {
		valid := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
		if valid {
			b.WriteRune(ch)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
