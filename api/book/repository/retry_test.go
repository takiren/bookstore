package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"bookstore/api/book/domain"
	"bookstore/api/book/repository"
	"bookstore/api/config"
)

// stubRepository は失敗回数を制御できるテスト用スタブ。
type stubRepository struct {
	failUntil int // この回数まで err を返す（1始まり）
	calls     int
	err       error
	books     []*domain.Book
}

func (s *stubRepository) ListBooks(_ context.Context, _ repository.ListBooksParams) ([]*domain.Book, error) {
	s.calls++
	if s.calls <= s.failUntil {
		return nil, s.err
	}
	return s.books, nil
}

func lockErr() error {
	return &pgconn.PgError{Code: "55P03", Message: "could not obtain lock"}
}

func deadlockErr() error {
	return &pgconn.PgError{Code: "40P01", Message: "deadlock detected"}
}

func testRetryConfig() config.RetryConfig {
	return config.RetryConfig{
		MaxRetries:     3,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		BackoffFactor:  2.0,
	}
}

// TestRetry_SucceedsAfterRetriableFailures は、リトライ可能なエラーが続いた後に
// 成功するとデータが正しく返ることを確認する。
func TestRetry_SucceedsAfterRetriableFailures(t *testing.T) {
	want := []*domain.Book{{Title: "Go Book"}}
	stub := &stubRepository{failUntil: 2, err: lockErr(), books: want}

	var sleeps []time.Duration
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(d time.Duration) {
		sleeps = append(sleeps, d)
	})

	books, err := repo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 1 || books[0].Title != want[0].Title {
		t.Errorf("got books %v, want %v", books, want)
	}
	// 2回失敗 → 3回目で成功: 合計3コール、sleep 2回
	if stub.calls != 3 {
		t.Errorf("calls = %d, want 3", stub.calls)
	}
	if len(sleeps) != 2 {
		t.Errorf("sleeps = %d, want 2", len(sleeps))
	}
}

// TestRetry_FailsAfterMaxRetries は MaxRetries を超えるとエラーを返すことを確認する。
func TestRetry_FailsAfterMaxRetries(t *testing.T) {
	stub := &stubRepository{failUntil: 99, err: lockErr()}
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) {})

	_, err := repo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// MaxRetries=3: 初回1回 + リトライ3回 = 計4回
	if stub.calls != 4 {
		t.Errorf("calls = %d, want 4", stub.calls)
	}
}

// TestRetry_DoesNotRetryNonRetriableError はリトライ不可なエラーは即座に返ることを確認する。
func TestRetry_DoesNotRetryNonRetriableError(t *testing.T) {
	stub := &stubRepository{failUntil: 99, err: errors.New("unexpected db error")}
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) {})

	_, err := repo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if stub.calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry)", stub.calls)
	}
}

// TestRetry_SucceedsOnFirstAttemptDoesNotSleep は初回成功時に sleep しないことを確認する。
func TestRetry_SucceedsOnFirstAttemptDoesNotSleep(t *testing.T) {
	stub := &stubRepository{books: []*domain.Book{{Title: "Book"}}}
	var sleepCount int
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) { sleepCount++ })

	books, err := repo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 1 {
		t.Errorf("got %d books, want 1", len(books))
	}
	if sleepCount != 0 {
		t.Errorf("sleepCount = %d, want 0", sleepCount)
	}
}

// TestRetry_DeadlockIsRetriable はデッドロックエラーもリトライ対象であることを確認する。
func TestRetry_DeadlockIsRetriable(t *testing.T) {
	stub := &stubRepository{failUntil: 1, err: deadlockErr(), books: []*domain.Book{{Title: "Book"}}}
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) {})

	books, err := repo.ListBooks(context.Background(), repository.ListBooksParams{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 1 {
		t.Errorf("got %d books, want 1", len(books))
	}
	if stub.calls != 2 {
		t.Errorf("calls = %d, want 2", stub.calls)
	}
}

// TestRetry_RespectsContextCancellationBeforeSleep はsleep前のキャンセルを確実に検知することを確認する。
func TestRetry_RespectsContextCancellationBeforeSleep(t *testing.T) {
	stub := &stubRepository{failUntil: 99, err: lockErr()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 最初から cancelled な状態で呼ぶ

	var sleepCount int
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) { sleepCount++ })

	_, err := repo.ListBooks(ctx, repository.ListBooksParams{Limit: 10})
	// 初回 attempt=0 は ctx チェックなしで実行され lockErr を返す。
	// attempt=1 の ctx.Err() チェックで即座に context.Canceled が返る。
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want context.Canceled", err)
	}
	if sleepCount != 0 {
		t.Errorf("sleepCount = %d, want 0 (sleep should not be reached)", sleepCount)
	}
}

// TestRetry_RespectsContextCancellationAfterSleep はsleep後のキャンセルを検知することを確認する。
func TestRetry_RespectsContextCancellationAfterSleep(t *testing.T) {
	stub := &stubRepository{failUntil: 99, err: lockErr()}
	ctx, cancel := context.WithCancel(context.Background())

	sleepCount := 0
	repo := repository.NewRetryableBookRepositoryWithSleep(stub, testRetryConfig(), func(time.Duration) {
		sleepCount++
		if sleepCount == 1 {
			cancel() // 最初の sleep 中にキャンセル
		}
	})

	_, err := repo.ListBooks(ctx, repository.ListBooksParams{Limit: 10})
	// sleep 後の ctx.Err() チェックで確実に検知される。
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want context.Canceled", err)
	}
	// 1回 sleep した後に検知されるので sleepCount は 1
	if sleepCount != 1 {
		t.Errorf("sleepCount = %d, want 1", sleepCount)
	}
}
