package retry

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

// Config はリトライ回数と指数バックオフ（equal jitter）を制御する。
type Config struct {
	MaxRetries     int // 初回実行に加えて行うリトライ回数
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	BackoffFactor  float64
}

// Option は Retrier の挙動を調整する。
type Option func(*settings)

type settings struct {
	sleep func(time.Duration)
}

// WithSleep は待機処理を差し替える（主にテスト用）。
func WithSleep(sleep func(time.Duration)) Option {
	return func(s *settings) { s.sleep = sleep }
}

// Retrier は指数バックオフ + jitter で操作をリトライする汎用ヘルパー。
type Retrier[T any] struct {
	cfg         Config
	shouldRetry func(error) bool
	sleep       func(time.Duration)
}

// New は Retrier を生成する。shouldRetry はエラーがリトライ可能かを判定する。
// shouldRetry が nil の場合は常にリトライする。
func New[T any](cfg Config, shouldRetry func(error) bool, opts ...Option) *Retrier[T] {
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if shouldRetry == nil {
		shouldRetry = func(error) bool { return true }
	}
	s := &settings{sleep: time.Sleep}
	for _, o := range opts {
		o(s)
	}
	return &Retrier[T]{cfg: cfg, shouldRetry: shouldRetry, sleep: s.sleep}
}

// Do は op を実行し、リトライ可能なエラーならバックオフしてリトライする。
// 成功・ctx キャンセル・リトライ不可エラー・MaxRetries 超過のいずれかで終了する。
func (r *Retrier[T]) Do(ctx context.Context, op func(context.Context) (T, error)) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt <= r.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			if err := ctx.Err(); err != nil {
				return zero, err
			}
			r.sleep(r.backoff(attempt))
			if err := ctx.Err(); err != nil {
				return zero, err
			}
		}
		result, err := op(ctx)
		if err == nil {
			return result, nil
		}
		if !r.shouldRetry(err) {
			return zero, err
		}
		lastErr = err
	}
	return zero, fmt.Errorf("max retries (%d) exceeded: %w", r.cfg.MaxRetries, lastErr)
}

// backoff は equal jitter を適用した待機時間を返す。attempt は 1 始まり。
func (r *Retrier[T]) backoff(attempt int) time.Duration {
	exp := math.Pow(r.cfg.BackoffFactor, float64(attempt-1))
	base := time.Duration(float64(r.cfg.InitialBackoff) * exp)
	base = min(base, r.cfg.MaxBackoff)
	half := base / 2
	return half + time.Duration(rand.Float64()*float64(half))
}
