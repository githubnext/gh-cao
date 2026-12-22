package githubapp

import (
	"context"
	"errors"
	"math"
	"time"
)

// ReadGovernor shares GitHub rate-limit state across server instances.
type ReadGovernor interface {
	Reserve(context.Context, int64) (int, error)
	Observe(context.Context, int64, int, time.Time) error
	Park(context.Context, int64, time.Time) error
	Headroom(context.Context, int64) (int, time.Time, error)
}

// ReadBudget accounts for interactive Git data reads against an installation.
type ReadBudget struct {
	Governor ReadGovernor
	Probe    func(context.Context, int64) (int, time.Time, error)
}

type ReadThrottledError struct {
	RetryAfter time.Duration
}

func (*ReadThrottledError) Error() string { return "GitHub read is temporarily throttled" }

func RetryReadAfterSeconds(err error) (int, bool) {
	var throttled *ReadThrottledError
	if !errors.As(err, &throttled) {
		return 0, false
	}
	return max(1, int(math.Ceil(throttled.RetryAfter.Seconds()))), true
}

func (b ReadBudget) Reserve(ctx context.Context, installationID int64) error {
	if _, err := b.Governor.Reserve(ctx, installationID); err != nil {
		if errors.Is(err, ErrBudgetUnknown) {
			remaining, reset, rateErr := b.Probe(ctx, installationID)
			if rateErr != nil {
				return rateErr
			}
			if observeErr := b.Governor.Observe(ctx, installationID, remaining, reset); observeErr != nil {
				return observeErr
			}
			_, err = b.Governor.Reserve(ctx, installationID)
			if err == nil {
				return nil
			}
		}
		if !errors.Is(err, ErrBudgetExhausted) && !errors.Is(err, ErrInstallationParked) {
			return err
		}
		_, parkedTo, headroomErr := b.Governor.Headroom(ctx, installationID)
		if headroomErr != nil {
			return headroomErr
		}
		retryAfter := time.Minute
		if delay := time.Until(parkedTo); delay > 0 {
			retryAfter = delay
		}
		return &ReadThrottledError{RetryAfter: retryAfter}
	}
	return nil
}

func (b ReadBudget) Observe(ctx context.Context, installationID int64, response APIResponse, requestErr error) error {
	if !response.Reset.IsZero() || response.Remaining > 0 {
		if err := b.Governor.Observe(ctx, installationID, response.Remaining, response.Reset); err != nil {
			return err
		}
	}
	var retryAt time.Time
	switch {
	case response.RetryAfter > 0:
		retryAt = time.Now().UTC().Add(response.RetryAfter)
	case response.Remaining == 0 && response.Reset.After(time.Now()):
		retryAt = response.Reset
	case response.StatusCode == 429 || response.Secondary:
		retryAt = time.Now().UTC().Add(time.Minute)
	}
	if !retryAt.IsZero() {
		if err := b.Governor.Park(ctx, installationID, retryAt); err != nil {
			return err
		}
		if requestErr != nil {
			return &ReadThrottledError{RetryAfter: max(time.Until(retryAt), time.Second)}
		}
	}
	return requestErr
}
