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
	SELECT p.id, p.slug, p.name, p.category_id, COALESCE(c.name, ''), p.description, p.image_url, p.price_units, p.enabled, p.sort_order,
	       COUNT(i.id) FILTER (WHERE i.status = 'available')::int AS stock,
	       p.created_at, p.updated_at
	FROM market_products p
	LEFT JOIN market_categories c ON c.id = p.category_id
	LEFT JOIN market_inventory_items i ON i.product_id = p.id`

// ListProducts 查询商品及实时可用库存。includeDisabled 仅供管理员使用。
func (s *Store) ListProducts(ctx context.Context, includeDisabled bool) ([]Product, error) {
	query := productSelect
	if includeDisabled {
		query += ` WHERE p.deleted_at IS NULL`
	} else {
		query += ` WHERE p.deleted_at IS NULL AND p.enabled = TRUE AND (p.category_id IS NULL OR c.enabled = TRUE)`
	}
	query += ` GROUP BY p.id, c.name ORDER BY p.sort_order ASC, p.id DESC`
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
		WHERE p.id = $1 AND p.deleted_at IS NULL
		GROUP BY p.id, c.name`, id)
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
		INSERT INTO market_products (slug, name, category_id, description, image_url, price_units, enabled, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`, m.Slug, m.Name, m.CategoryID, m.Description, m.ImageURL, m.PriceUnits, m.Enabled, m.SortOrder,
	).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, fmt.Errorf("商品标识已存在: %w", ErrAlreadyExists)
		}
		if isForeignKeyViolation(err) {
			return Product{}, fmt.Errorf("商品分类不存在: %w", ErrInvalidCategory)
		}
		return Product{}, err
	}
	return s.GetProduct(ctx, id)
}

// UpdateProduct 更新商品。
func (s *Store) UpdateProduct(ctx context.Context, id int64, m ProductMutation) (Product, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_products
		SET slug = $2, name = $3, category_id = $4,
		    description = $5, image_url = $6, price_units = $7,
		    enabled = $8, sort_order = $9, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id, m.Slug, m.Name, m.CategoryID, m.Description, m.ImageURL, m.PriceUnits, m.Enabled, m.SortOrder)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, fmt.Errorf("商品标识已存在: %w", ErrAlreadyExists)
		}
		if isForeignKeyViolation(err) {
			return Product{}, fmt.Errorf("商品分类不存在: %w", ErrInvalidCategory)
		}
		return Product{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return Product{}, ErrNotFound
	}
	return s.GetProduct(ctx, id)
}

// SetProductEnabled 单独更新商品上架状态，避免覆盖其他商品字段。
func (s *Store) SetProductEnabled(ctx context.Context, id int64, enabled bool) (Product, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_products SET enabled = $2, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id, enabled)
	if err != nil {
		return Product{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return Product{}, ErrNotFound
	}
	return s.GetProduct(ctx, id)
}

// DeleteProduct 软删除商品，保留历史订单与库存关联。
func (s *Store) DeleteProduct(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_products
		SET enabled = FALSE,
		    deleted_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ProductImageInUse 判断商品图片是否仍被任一未删除商品引用。
func (s *Store) ProductImageInUse(ctx context.Context, imageURL string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM market_products WHERE image_url = $1 AND deleted_at IS NULL)`, imageURL,
	).Scan(&exists)
	return exists, err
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
	if err := tx.QueryRowContext(ctx, `SELECT id FROM market_products WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, productID).Scan(&lockedID); err != nil {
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

// ListInventory 分页查询商品库存密文及各状态数量。
func (s *Store) ListInventory(ctx context.Context, productID int64, status string, limit, offset int) ([]InventoryItem, int64, InventoryCounts, error) {
	var productExists bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM market_products WHERE id = $1 AND deleted_at IS NULL)`, productID,
	).Scan(&productExists); err != nil {
		return nil, 0, InventoryCounts{}, err
	}
	if !productExists {
		return nil, 0, InventoryCounts{}, ErrNotFound
	}

	var counts InventoryCounts
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FILTER (WHERE status = 'available'),
		       COUNT(*) FILTER (WHERE status = 'reserved'),
		       COUNT(*) FILTER (WHERE status = 'sold')
		FROM market_inventory_items
		WHERE product_id = $1`, productID,
	).Scan(&counts.Available, &counts.Reserved, &counts.Sold); err != nil {
		return nil, 0, InventoryCounts{}, err
	}

	where := `product_id = $1`
	args := []any{productID}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(` AND status = $%d`, len(args))
	}
	var total int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM market_inventory_items WHERE `+where, args...,
	).Scan(&total); err != nil {
		return nil, 0, InventoryCounts{}, err
	}

	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, product_id, payload_enc, status, order_id,
		       COALESCE((SELECT order_no FROM market_orders WHERE id = market_inventory_items.order_id), ''),
		       reserved_until, created_at, sold_at
		FROM market_inventory_items
		WHERE `+where+`
		ORDER BY id DESC
		LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, 0, InventoryCounts{}, err
	}
	defer rows.Close()
	items := make([]InventoryItem, 0, limit)
	for rows.Next() {
		var item InventoryItem
		if err := rows.Scan(&item.ID, &item.ProductID, &item.PayloadEnc, &item.Status,
			&item.OrderID, &item.OrderNo, &item.ReservedUntil, &item.CreatedAt, &item.SoldAt); err != nil {
			return nil, 0, InventoryCounts{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, InventoryCounts{}, err
	}
	return items, total, counts, nil
}

// DeleteAvailableInventory 删除尚未被订单占用的可售库存。
func (s *Store) DeleteAvailableInventory(ctx context.Context, productID, itemID int64) error {
	return s.mutateActiveProductInventory(ctx, productID, itemID, `
		DELETE FROM market_inventory_items
		WHERE id = $1 AND product_id = $2 AND status = 'available'`)
}

// MarkInventorySold 将可售库存标记为手工出货，不关联商城订单。
func (s *Store) MarkInventorySold(ctx context.Context, productID, itemID int64) error {
	return s.mutateActiveProductInventory(ctx, productID, itemID, `
		UPDATE market_inventory_items
		SET status = 'sold', sold_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND product_id = $2 AND status = 'available'`)
}

// RestoreManualInventory 将未关联订单的手工出货库存恢复为可售。
func (s *Store) RestoreManualInventory(ctx context.Context, productID, itemID int64) error {
	return s.mutateActiveProductInventory(ctx, productID, itemID, `
		UPDATE market_inventory_items
		SET status = 'available', sold_at = NULL, updated_at = NOW()
		WHERE id = $1 AND product_id = $2 AND status = 'sold' AND order_id IS NULL`)
}

func (s *Store) mutateActiveProductInventory(ctx context.Context, productID, itemID int64, query string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var lockedID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM market_products
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE`, productID).Scan(&lockedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	result, err := tx.ExecContext(ctx, query, itemID, productID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		return tx.Commit()
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM market_inventory_items WHERE id = $1 AND product_id = $2
		)`, itemID, productID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return ErrInvalidState
}

type productScanner interface {
	Scan(...any) error
}

func scanProduct(scanner productScanner) (Product, error) {
	var item Product
	err := scanner.Scan(&item.ID, &item.Slug, &item.Name, &item.CategoryID, &item.Category, &item.Description, &item.ImageURL, &item.PriceUnits,
		&item.Enabled, &item.SortOrder, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == "23503"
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
