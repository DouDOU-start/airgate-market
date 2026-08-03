package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

func TestDatabaseConstraintErrors(t *testing.T) {
	uniqueError := fmt.Errorf("写入商品: %w", &pq.Error{Code: "23505"})
	if !isUniqueViolation(uniqueError) {
		t.Fatal("应识别 PostgreSQL 唯一约束冲突")
	}

	foreignKeyError := fmt.Errorf("写入商品: %w", &pq.Error{Code: "23503"})
	if !isForeignKeyViolation(foreignKeyError) {
		t.Fatal("应识别 PostgreSQL 外键约束冲突")
	}
}

func TestNormalizeSlug(t *testing.T) {
	if got := NormalizeSlug("  Example Account / Pro  "); got != "example-account-pro" {
		t.Fatalf("NormalizeSlug() = %q，期望 example-account-pro", got)
	}
}

func TestDeleteProductKeepsSlug(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec(`
		UPDATE market_products
		SET enabled = FALSE,
		    deleted_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`).
		WithArgs(int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	dataStore := &Store{db: db}
	if err := dataStore.DeleteProduct(context.Background(), 7); err != nil {
		t.Fatalf("DeleteProduct() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProductImageInUseIgnoresDeletedProducts(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	imageURL := "/api/v1/product-images/test.png"
	mock.ExpectQuery(`SELECT EXISTS(SELECT 1 FROM market_products WHERE image_url = $1 AND deleted_at IS NULL)`).
		WithArgs(imageURL).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	dataStore := &Store{db: db}
	inUse, err := dataStore.ProductImageInUse(context.Background(), imageURL)
	if err != nil {
		t.Fatalf("ProductImageInUse() error = %v", err)
	}
	if inUse {
		t.Fatal("已删除商品不应阻止图片清理")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryMutationsRejectDeletedProduct(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Store) error
	}{
		{name: "删除库存", mutate: func(s *Store) error { return s.DeleteAvailableInventory(context.Background(), 3, 9) }},
		{name: "手工出货", mutate: func(s *Store) error { return s.MarkInventorySold(context.Background(), 3, 9) }},
		{name: "恢复库存", mutate: func(s *Store) error { return s.RestoreManualInventory(context.Background(), 3, 9) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			mock.ExpectBegin()
			mock.ExpectQuery(`
				SELECT id FROM market_products
				WHERE id = $1 AND deleted_at IS NULL
				FOR UPDATE`).
				WithArgs(int64(3)).
				WillReturnError(sql.ErrNoRows)
			mock.ExpectRollback()

			if err := tt.mutate(&Store{db: db}); !errors.Is(err, ErrNotFound) {
				t.Fatalf("库存操作 error = %v，期望 ErrNotFound", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestActiveSlugMigration(t *testing.T) {
	body, err := migrationFS.ReadFile("migrations/008_product_active_slug.sql")
	if err != nil {
		t.Fatal(err)
	}
	migration := string(body)
	for _, expected := range []string{
		"DROP CONSTRAINT IF EXISTS market_products_slug_key",
		"CREATE UNIQUE INDEX IF NOT EXISTS market_products_active_slug",
		"WHERE deleted_at IS NULL",
	} {
		if !strings.Contains(migration, expected) {
			t.Fatalf("008 migration 缺少 %q", expected)
		}
	}
}
