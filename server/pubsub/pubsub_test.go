package pubsub

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
)

func TestPostgresPubSub_Notify(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		db := testutils.GetPgDatabase(t)
		channelName := gofakeit.UUID()
		log := testutils.GetLog(t).With("channel", channelName)

		ps := NewPostgresPubSub(log, db)

		accountId := models.NewID[models.Account]()
		listener, err := ps.Subscribe(
			context.Background(),
			accountId,
			channelName,
		)
		assert.NoError(
			t,
			err,
			"must not receive an error just trying to subscribe to a channel",
		)

		var wg sync.WaitGroup
		wg.Add(1)

		deadline := time.NewTimer(10 * time.Second)
		var counter int64
		go func() {
			defer wg.Done()
			time.Sleep(1 * time.Second)
			log.Info("sending test notification")
			err = ps.Notify(
				context.Background(),
				accountId,
				channelName,
				"test",
			)
		}()

		select {
		case <-deadline.C:
			log.Error(
				"pubsub deadline was reached before a notification was received",
			)
			t.FailNow()
			return
		case <-listener.Channel():
			log.Info("NOTIFICATION RECEIVED")
			atomic.AddInt64(&counter, 1)
		}

		assert.NoError(t, listener.Close(), "must close listener gracefully")
		assert.Equal(
			t,
			int64(1),
			atomic.LoadInt64(&counter),
			"counter should be incremented",
		)
		wg.Wait() // Wait for go routine to exit.
		assert.NoError(t, err, "must be able to notify on channel")
	})
}
