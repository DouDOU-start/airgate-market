package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const categorySelect = `
	SELECT c.id, c.name, c.enabled, c.sort_order, COUNT(p.id)::int,
	       c.created_at, c.updated_at
	FROM market_categories c
	LEFT JOIN market_products p ON p.category_id = c.id AND p.deleted_at IS NULL`

// ListCategories 查询分类及关联商品数量。
func (s *Store) ListCategories(ctx context.Context, includeDisabled bool) ([]Category, error) {
	query := categorySelect
	if !includeDisabled {
		query += ` WHERE c.enabled = TRUE`
	}
	query += ` GROUP BY c.id ORDER BY c.sort_order ASC, c.id ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Category, 0)
	for rows.Next() {
		item, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// CreateCategory 创建商品分类。
func (s *Store) CreateCategory(ctx context.Context, mutation CategoryMutation) (Category, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO market_categories (name, enabled, sort_order)
		VALUES ($1, $2, $3)
		RETURNING id`, mutation.Name, mutation.Enabled, mutation.SortOrder,
	).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return Category{}, fmt.Errorf("分类名称已存在: %w", ErrAlreadyExists)
		}
		return Category{}, err
	}
	return s.GetCategory(ctx, id)
}

// GetCategory 查询单个商品分类。
func (s *Store) GetCategory(ctx context.Context, id int64) (Category, error) {
	item, err := scanCategory(s.db.QueryRowContext(ctx, categorySelect+`
		WHERE c.id = $1
		GROUP BY c.id`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return item, err
}

// UpdateCategory 更新商品分类。
func (s *Store) UpdateCategory(ctx context.Context, id int64, mutation CategoryMutation) (Category, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE market_categories
		SET name = $2, enabled = $3, sort_order = $4, updated_at = NOW()
		WHERE id = $1`, id, mutation.Name, mutation.Enabled, mutation.SortOrder)
	if err != nil {
		if isUniqueViolation(err) {
			return Category{}, fmt.Errorf("分类名称已存在: %w", ErrAlreadyExists)
		}
		return Category{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return Category{}, ErrNotFound
	}
	return s.GetCategory(ctx, id)
}

// DeleteCategory 删除商品分类，关联商品自动转为未分类。
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM market_categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

type categoryScanner interface {
	Scan(...any) error
}

func scanCategory(scanner categoryScanner) (Category, error) {
	var item Category
	err := scanner.Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder, &item.ProductCount, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
