package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"time"

	_ "github.com/lib/pq"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Store 提供 Market 所有 PostgreSQL 持久化操作。
type Store struct {
	db *sql.DB
}

// Open 创建连接池并验证数据库连通性。
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接数据库: %w", err)
	}
	return &Store{db: db}, nil
}

// Close 关闭数据库连接池。
func (s *Store) Close() error { return s.db.Close() }

// DB 返回底层 *sql.DB，供运维/种子脚本使用。
func (s *Store) DB() *sql.DB { return s.db }

// Migrate 顺序执行内嵌的幂等 SQL migration。
func (s *Store) Migrate(ctx context.Context) error {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		body, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("执行 migration %s: %w", name, err)
		}
	}
	return nil
}
