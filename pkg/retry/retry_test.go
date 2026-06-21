package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"taki/bs/pkg/retry"
)

func testConfig() retry.Config {
	return retry.Config{
		MaxRetries:     3,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		BackoffFactor:  2.0,
	}
}

func TestDo_SucceedsAfterRetries(t *testing.T) {
	var calls int
	var sleeps int
	r := retry.New[int](testConfig(), func(error) bool { return true }, retry.WithSleep(func(time.Duration) { sleeps++ }))
	got, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		if calls < 3 {
			return 0, errors.New("transient")
		}
		return 42, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
	if sleeps != 2 {
		t.Errorf("sleeps = %d, want 2", sleeps)
	}
}

func TestDo_FailsAfterMaxRetries(t *testing.T) {
	var calls int
	r := retry.New[int](testConfig(), func(error) bool { return true }, retry.WithSleep(func(time.Duration) {}))
	_, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		return 0, errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// MaxRetries=3: 初回 + 3 リトライ = 4 回
	if calls != 4 {
		t.Errorf("calls = %d, want 4", calls)
	}
}

func TestDo_DoesNotRetryNonRetriable(t *testing.T) {
	var calls int
	r := retry.New[int](testConfig(), func(error) bool { return false }, retry.WithSleep(func(time.Duration) {}))
	_, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		return 0, errors.New("fatal")
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestDo_FirstAttemptDoesNotSleep(t *testing.T) {
	var sleeps int
	r := retry.New[int](testConfig(), func(error) bool { return true }, retry.WithSleep(func(time.Duration) { sleeps++ }))
	_, err := r.Do(context.Background(), func(context.Context) (int, error) { return 7, nil })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sleeps != 0 {
		t.Errorf("sleeps = %d, want 0", sleeps)
	}
}

func TestDo_ContextCancelledBeforeSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var sleeps int
	r := retry.New[int](testConfig(), func(error) bool { return true }, retry.WithSleep(func(time.Duration) { sleeps++ }))
	_, err := r.Do(ctx, func(context.Context) (int, error) { return 0, errors.New("transient") })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	if sleeps != 0 {
		t.Errorf("sleeps = %d, want 0", sleeps)
	}
}

func TestDo_ContextCancelledAfterSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var sleeps int
	r := retry.New[int](testConfig(), func(error) bool { return true }, retry.WithSleep(func(time.Duration) {
		sleeps++
		cancel()
	}))
	_, err := r.Do(ctx, func(context.Context) (int, error) { return 0, errors.New("transient") })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	if sleeps != 1 {
		t.Errorf("sleeps = %d, want 1", sleeps)
	}
}
