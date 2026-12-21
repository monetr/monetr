package throttle_test

import (
	"testing"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/cache"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/throttle"
	"github.com/stretchr/testify/assert"
)

func TestThrottleMultifactor(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		memoryCache := cache.NewLRUCache(
			testutils.GetLog(t),
			clock,
			config.MemoryCache{
				MaxKeys: 128,
			},
		)
		loginId := models.NewID[models.Login]()

		for i := range 10 {
			err := throttle.ThrottleMultifactor(
				t.Context(),
				memoryCache,
				loginId,
				clock.Now(),
			)
			assert.NoError(t, err, "attempt %d should not be throttled", i+1)
		}

		err := throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.EqualError(
			t,
			err,
			"too many requests",
			"attempt over the limit should be throttled",
		)
	})

	t.Run("window resets", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		memoryCache := cache.NewLRUCache(
			testutils.GetLog(t),
			clock,
			config.MemoryCache{
				MaxKeys: 128,
			},
		)
		loginId := models.NewID[models.Login]()

		for range 10 {
			err := throttle.ThrottleMultifactor(
				t.Context(),
				memoryCache,
				loginId,
				clock.Now(),
			)
			assert.NoError(t, err, "must not be throttled yet")
		}

		err := throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.EqualError(
			t,
			err,
			"too many requests",
			"must be throttled before the window ends",
		)

		clock.Add(10 * time.Minute)

		err = throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.NoError(
			t,
			err,
			"should not be throttled once the next window starts",
		)
	})

	t.Run("hourly limit", func(t *testing.T) {
		t.Parallel()

		// Stay under the short limit in each window but use up all 30 attempts for
		// the hour, the next attempt is in a fresh short window and must still be
		// throttled.
		clock := clock.NewMock()
		memoryCache := cache.NewLRUCache(
			testutils.GetLog(t),
			clock,
			config.MemoryCache{
				MaxKeys: 128,
			},
		)
		loginId := models.NewID[models.Login]()

		for range 3 {
			for range 10 {
				err := throttle.ThrottleMultifactor(
					t.Context(),
					memoryCache,
					loginId,
					clock.Now(),
				)
				assert.NoError(t, err, "must not be throttled yet")
			}
			clock.Add(10 * time.Minute)
		}

		err := throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.EqualError(
			t,
			err,
			"too many requests",
			"should be throttled by the hourly limit",
		)

		clock.Add(30 * time.Minute)

		err = throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.NoError(
			t,
			err,
			"should not be throttled once the next hour starts",
		)
	})

	t.Run("separate logins", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		memoryCache := cache.NewLRUCache(
			testutils.GetLog(t),
			clock,
			config.MemoryCache{
				MaxKeys: 128,
			},
		)
		throttledLoginId := models.NewID[models.Login]()
		otherLoginId := models.NewID[models.Login]()

		for range 11 {
			_ = throttle.ThrottleMultifactor(
				t.Context(),
				memoryCache,
				throttledLoginId,
				clock.Now(),
			)
		}

		err := throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			throttledLoginId,
			clock.Now(),
		)
		assert.EqualError(t, err, "too many requests", "must be throttled")

		err = throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			otherLoginId,
			clock.Now(),
		)
		assert.NoError(t, err, "other login should not be throttled")
	})
}

func TestResetMultifactor(t *testing.T) {
	t.Parallel()

	clock := clock.NewMock()
	memoryCache := cache.NewLRUCache(
		testutils.GetLog(t),
		clock,
		config.MemoryCache{
			MaxKeys: 128,
		},
	)
	loginId := models.NewID[models.Login]()

	for range 10 {
		err := throttle.ThrottleMultifactor(
			t.Context(),
			memoryCache,
			loginId,
			clock.Now(),
		)
		assert.NoError(t, err, "must not be throttled yet")
	}

	err := throttle.ThrottleMultifactor(
		t.Context(),
		memoryCache,
		loginId,
		clock.Now(),
	)
	assert.EqualError(
		t,
		err,
		"too many requests",
		"must be throttled before reset",
	)

	err = throttle.ResetMultifactor(
		t.Context(),
		memoryCache,
		loginId,
		clock.Now(),
	)
	assert.NoError(t, err, "must be able to reset attempts")

	err = throttle.ThrottleMultifactor(
		t.Context(),
		memoryCache,
		loginId,
		clock.Now(),
	)
	assert.NoError(t, err, "should not be throttled after reset")
}
