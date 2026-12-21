package throttle

import (
	"context"
	"fmt"
	"time"

	"github.com/monetr/monetr/server/cache"
	"github.com/monetr/monetr/server/crumbs"
	"github.com/monetr/monetr/server/models"
	"github.com/pkg/errors"
)

const (
	multifactorAttemptWindow       = 10 * time.Minute
	multifactorMaxAttempts         = 10
	multifactorHourlyAttemptWindow = time.Hour
	multifactorMaxHourlyAttempts   = 30
)

func multifactorAttemptKeys(
	loginId models.ID[models.Login],
	now time.Time,
) (attemptsKey string, hourlyAttemptsKey string) {
	attemptsKey = fmt.Sprintf(
		"monetr:%s:totp:%d",
		loginId,
		now.Unix()/int64(multifactorAttemptWindow.Seconds()),
	)
	hourlyAttemptsKey = fmt.Sprintf(
		"monetr:%s:totp:hour:%d",
		loginId,
		now.Unix()/int64(multifactorHourlyAttemptWindow.Seconds()),
	)
	return attemptsKey, hourlyAttemptsKey
}

// ThrottleMultifactor controls the rate limit for multifactor authentication,
// call it before validating any form of multifactor authentication provided by
// a client and if it returns an error then reject the request before performing
// any additional work. If an [ErrTooManyRequests] is returned then the request
// is being throttled, if any other error is returned then something is wrong
// and an internal error can be surfaced instead. If no error is returned then
// the request is not being throttled.
func ThrottleMultifactor(
	ctx context.Context,
	cache cache.Cache,
	loginId models.ID[models.Login],
	now time.Time,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	// Count the attempt before we check the code. This way a bunch of requests
	// sent at the same time can't all get checked before any of them are counted.
	attemptsKey, hourlyAttemptsKey := multifactorAttemptKeys(
		loginId,
		now,
	)
	attempts, err := cache.Increment(
		span.Context(),
		attemptsKey,
		multifactorAttemptWindow,
	)
	if err != nil {
		return errors.Wrap(err, "failed to increment mfa attempt counter")
	}

	hourlyAttempts, err := cache.Increment(
		span.Context(),
		hourlyAttemptsKey,
		multifactorHourlyAttemptWindow,
	)
	if err != nil {
		return errors.Wrap(
			err,
			"failed to increment hourly mfa attempt counter",
		)
	}

	// If they are over the limit then don't even check the code, even a correct
	// code is rejected until the window is over.
	if attempts > multifactorMaxAttempts ||
		hourlyAttempts > multifactorMaxHourlyAttempts {
		return errors.WithStack(ErrTooManyRequests)
	}

	return nil
}

func ResetMultifactor(
	ctx context.Context,
	cache cache.Cache,
	loginId models.ID[models.Login],
	now time.Time,
) error {
	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	attemptsKey, hourlyAttemptsKey := multifactorAttemptKeys(
		loginId,
		now,
	)

	if err := cache.Delete(span.Context(), attemptsKey); err != nil {
		return errors.Wrap(err, "failed to reset totp attempts")
	}

	if err := cache.Delete(span.Context(), hourlyAttemptsKey); err != nil {
		return errors.Wrap(err, "failed to reset totp attempts")
	}

	return nil
}
