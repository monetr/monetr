package database_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun/driver/pgdriver"
)

func TestGetDatabase(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		options := pgdriver.NewConnector(testutils.GetPgOptions(t)...).Config()
		log := testutils.GetLog(t)

		parts := strings.SplitN(options.Addr, ":", 2)
		address, portStr := parts[0], parts[1]
		port, err := strconv.ParseInt(portStr, 10, 64)
		assert.NoError(t, err, "must be able to convert port to int")
		config := config.Configuration{
			PostgreSQL: config.PostgreSQL{
				Address:  address,
				Port:     int(port),
				Username: options.User,
				Password: options.Password,
				Database: options.Database,
				Migrate:  false,
			},
		}

		db, err := database.GetDatabase(log, config)
		assert.NoError(t, err, "must be able to connect to database")
		assert.NoError(
			t,
			db.PingContext(t.Context()),
			"must be able to ping database",
		)
		assert.NoError(t, db.Close(), "must be able to close db connection")
	})
}
