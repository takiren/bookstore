//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"bookstore/api/book/domain"
	"bookstore/api/book/repository"
	"bookstore/api/config"
)

// failOnceThenDelegate は最初の呼び出しだけ err を返し、以降は delegate に委譲する。
type failOnceThenDelegate struct {
	delegate repository.BookRepository
	err      error
	calls    int
}

func (f *failOnceThenDelegate) ListBooks(ctx context.Context, params repository.ListBooksParams) ([]*domain.Book, error) {
	f.calls++
	if f.calls == 1 {
		return nil, f.err
	}
	return f.delegate.ListBooks(ctx, params)
}

// TestRetryableRepository_RetrievesDataAfterRetry は、一時的なロックエラー後に
// リトライして実際のデータを取得できることを統合テストで確認する。
func TestRetryableRepository_RetrievesDataAfterRetry(t *testing.T) {
	pool := newTestPool(t)
	defer pool.Close()
	cleanBooks(t, pool)

	insertBook(t, pool, "9784873119038", "Go Programming", domain.BookStatusUnread)

	realRepo := repository.NewBookRepository(pool)
	inner := &failOnceThenDelegate{
		delegate: realRepo,
		err:      &pgconn.PgError{Code: "55P03", Message: "could not obtain lock"},
	}

	cfg := config.RetryConfig{
		MaxRetries:     3,
		InitialBackoff: 1 * time.Millisecond, // テストなので最小化
		MaxBackoff:     10 * time.Millisecond,
		BackoffFactor:  2.0,
	}
	retryRepo := repository.NewRetryableBookRepositoryWithSleep(inner, cfg, func(time.Duration) {})

	books, err := retryRepo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 1 {
		t.Fatalf("got %d books, want 1", len(books))
	}
	if books[0].Title != "Go Programming" {
		t.Errorf("title = %q, want %q", books[0].Title, "Go Programming")
	}
	if inner.calls != 2 {
		t.Errorf("calls = %d, want 2 (1 fail + 1 success)", inner.calls)
	}
}

// TestRetryableRepository_ReturnsErrorAfterMaxRetries は MaxRetries 到達後にエラーを返すことを確認する。
func TestRetryableRepository_ReturnsErrorAfterMaxRetries(t *testing.T) {
	alwaysFail := &stubRepository{
		failUntil: 99,
		err:       &pgconn.PgError{Code: "55P03", Message: "could not obtain lock"},
	}

	cfg := config.RetryConfig{
		MaxRetries:     2,
		InitialBackoff: 1 * time.Millisecond,
		MaxBackoff:     10 * time.Millisecond,
		BackoffFactor:  2.0,
	}
	retryRepo := repository.NewRetryableBookRepositoryWithSleep(alwaysFail, cfg, func(time.Duration) {})

	_, err := retryRepo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err == nil {
		t.Fatal("expected error after max retries, got nil")
	}
	// MaxRetries=2: 初回1回 + リトライ2回 = 計3回
	if alwaysFail.calls != 3 {
		t.Errorf("calls = %d, want 3", alwaysFail.calls)
	}
}
