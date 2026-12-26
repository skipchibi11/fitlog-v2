// Package persistence は PostgreSQL への接続と Repository の実装を提供する。
package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool は接続プールを作成する。接続は遅延確立されるため、
// DB停止中でもプロセスは起動でき、状態は readiness で判定する。
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// 元のエラーは接続文字列を含みうるため、呼び出し元（ログ）に渡さない
		return nil, errors.New("DATABASE_URL is invalid")
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}
