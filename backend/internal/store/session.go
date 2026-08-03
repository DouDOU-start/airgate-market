package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// CreateSession 保存服务端会话。
func (s *Store) CreateSession(ctx context.Context, session Session) (Session, error) {
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO market_sessions
			(token_hash, user_sub, email, name, role, access_token_enc, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`,
		session.TokenHash, session.UserSub, session.Email, session.Name, session.Role,
		session.AccessTokenEnc, session.ExpiresAt,
	).Scan(&session.ID, &session.CreatedAt)
	return session, err
}

// FindSession 按 token hash 查找未过期会话。
func (s *Store) FindSession(ctx context.Context, tokenHash string) (Session, error) {
	var item Session
	err := s.db.QueryRowContext(ctx, `
		SELECT id, token_hash, user_sub, email, name, role, access_token_enc, expires_at, created_at
		FROM market_sessions
		WHERE token_hash = $1 AND expires_at > NOW()`, tokenHash,
	).Scan(&item.ID, &item.TokenHash, &item.UserSub, &item.Email, &item.Name, &item.Role,
		&item.AccessTokenEnc, &item.ExpiresAt, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	return item, err
}

// FindLatestSessionByUserSub 查找用户最近一条未过期会话（用于管理员代退款等）。
func (s *Store) FindLatestSessionByUserSub(ctx context.Context, userSub string) (Session, error) {
	var item Session
	err := s.db.QueryRowContext(ctx, `
		SELECT id, token_hash, user_sub, email, name, role, access_token_enc, expires_at, created_at
		FROM market_sessions
		WHERE user_sub = $1 AND expires_at > NOW()
		ORDER BY expires_at DESC, id DESC
		LIMIT 1`, userSub,
	).Scan(&item.ID, &item.TokenHash, &item.UserSub, &item.Email, &item.Name, &item.Role,
		&item.AccessTokenEnc, &item.ExpiresAt, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	return item, err
}

// DeleteSession 删除当前会话。
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM market_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteExpiredSessions 清理过期会话。
func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM market_sessions WHERE expires_at <= $1`, time.Now())
	return err
}
