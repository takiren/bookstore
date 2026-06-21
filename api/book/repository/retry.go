package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"bookstore/api/book/domain"
	"bookstore/api/config"

	"taki/bs/pkg/retry"
)

// retriableErrorCodes は一時的なロック競合など、リトライで回復する可能性のある PostgreSQL エラーコード。
var retriableErrorCodes = map[string]bool{
	"40001": true, // serialization_failure
	"40P01": true, // deadlock_detected
	"55P03": true, // lock_not_available
}

type retryableBookRepository struct {
	inner   BookRepository
	retrier *retry.Retrier[[]*domain.Book]
}

// NewRetryableBookRepository は inner を指数バックオフ+jitter リトライでラップする。
func NewRetryableBookRepository(inner BookRepository, cfg config.RetryConfig) BookRepository {
	return newRetryableBookRepository(inner, cfg)
}

func newRetryableBookRepository(inner BookRepository, cfg config.RetryConfig, opts ...retry.Option) BookRepository {
	return &retryableBookRepository{
		inner:   inner,
		retrier: retry.New[[]*domain.Book](toRetryConfig(cfg), isRetriable, opts...),
	}
}

func (r *retryableBookRepository) ListBooks(ctx context.Context, params ListBooksParams) ([]*domain.Book, error) {
	return r.retrier.Do(ctx, func(ctx context.Context) ([]*domain.Book, error) {
		return r.inner.ListBooks(ctx, params)
	})
}

func toRetryConfig(cfg config.RetryConfig) retry.Config {
	return retry.Config{
		MaxRetries:     cfg.MaxRetries,
		InitialBackoff: cfg.InitialBackoff,
		MaxBackoff:     cfg.MaxBackoff,
		BackoffFactor:  cfg.BackoffFactor,
	}
}

func isRetriable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && retriableErrorCodes[pgErr.Code]
}
