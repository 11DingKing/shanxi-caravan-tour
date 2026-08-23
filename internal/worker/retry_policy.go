package worker

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"time"
)

type RetryPolicy struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Jitter       time.Duration
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{MaxAttempts: 5, InitialDelay: time.Second, MaxDelay: 10 * time.Minute, Jitter: 250 * time.Millisecond}
}
func (p RetryPolicy) Valid() bool {
	return p.MaxAttempts > 0 && p.InitialDelay > 0 && p.MaxDelay >= p.InitialDelay
}
func (p RetryPolicy) Delay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := float64(p.InitialDelay) * math.Pow(2, float64(attempt-1))
	if d > float64(p.MaxDelay) {
		d = float64(p.MaxDelay)
	}
	if p.Jitter > 0 {
		d += float64(time.Duration(rand.Int63n(int64(p.Jitter))))
	}
	return time.Duration(d)
}
func (p RetryPolicy) ShouldRetry(attempt int, err error) bool {
	return err != nil && p.Valid() && attempt < p.MaxAttempts && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}
func (p RetryPolicy) Next(attempt int, now time.Time) (time.Time, bool) {
	if attempt >= p.MaxAttempts {
		return time.Time{}, false
	}
	return now.Add(p.Delay(attempt + 1)), true
}
func (p RetryPolicy) Schedule(attempt int, now time.Time) (time.Time, error) {
	if !p.Valid() {
		return time.Time{}, errors.New("invalid retry policy")
	}
	next, ok := p.Next(attempt, now)
	if !ok {
		return time.Time{}, errors.New("retry exhausted")
	}
	return next, nil
}

type RetryState struct {
	Attempts  int
	LastError string
	NextRun   time.Time
	Permanent bool
}

func (p RetryPolicy) Mark(state RetryState, err error, now time.Time) RetryState {
	state.Attempts++
	if err != nil {
		state.LastError = err.Error()
	}
	if !p.ShouldRetry(state.Attempts-1, err) {
		state.Permanent = err != nil
		return state
	}
	state.NextRun, _ = p.Next(state.Attempts, now)
	return state
}
func (p RetryPolicy) Run(ctx context.Context, attempt int, fn func(context.Context) error) (RetryState, error) {
	state := RetryState{Attempts: attempt}
	for {
		if err := ctx.Err(); err != nil {
			return state, err
		}
		err := fn(ctx)
		if err == nil {
			return state, nil
		}
		state = p.Mark(state, err, time.Now())
		if state.Permanent {
			return state, err
		}
		delay := time.Until(state.NextRun)
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return state, ctx.Err()
			case <-timer.C:
			}
		}
	}
}
func (p RetryPolicy) Backoff(attempts []int) []time.Duration {
	out := make([]time.Duration, 0, len(attempts))
	for _, n := range attempts {
		out = append(out, p.Delay(n))
	}
	return out
}
func (p RetryPolicy) Exhausted(attempt int) bool { return attempt >= p.MaxAttempts }
func (p RetryPolicy) Remaining(attempt int) int {
	if attempt >= p.MaxAttempts {
		return 0
	}
	return p.MaxAttempts - attempt
}
func (p RetryPolicy) Normalize(attempt int) int {
	if attempt < 0 {
		return 0
	}
	if attempt > p.MaxAttempts {
		return p.MaxAttempts
	}
	return attempt
}
func (p RetryPolicy) WithMaxAttempts(n int) RetryPolicy            { p.MaxAttempts = n; return p }
func (p RetryPolicy) WithInitialDelay(d time.Duration) RetryPolicy { p.InitialDelay = d; return p }
func (p RetryPolicy) WithMaxDelay(d time.Duration) RetryPolicy     { p.MaxDelay = d; return p }
