package repository

import (
	"time"

	"bookstore/api/config"

	"taki/bs/pkg/retry"
)

// NewRetryableBookRepositoryWithSleep は sleep を注入可能にしたテスト専用コンストラクタ。
func NewRetryableBookRepositoryWithSleep(inner BookRepository, cfg config.RetryConfig, sleep func(time.Duration)) BookRepository {
	return newRetryableBookRepository(inner, cfg, retry.WithSleep(sleep))
}
