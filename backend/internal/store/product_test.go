package store

import (
	"fmt"
	"testing"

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
