package fixtures

import (
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/encryptiontest"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

// GivenIHaveEncryption makes sure the test's database has encryption set up
// with encryptiontest.SecretboxKey and returns a keyring for it. Every test
// database uses that same key, so this is safe to call on the shared database
// from any number of tests and packages at once.
func GivenIHaveEncryption(t *testing.T, clock clock.Clock) encryption.Encryption {
	db := testutils.GetPgDatabase(t)
	log := testutils.GetLog(t)
	configuration := config.Configuration{
		Encryption: encryptiontest.Configuration(),
	}

	keyring, err := encryption.Start(
		t.Context(),
		log,
		clock,
		configuration,
		db,
		encryption.Bootstrap{},
	)
	if errors.Is(err, encryption.ErrEncryptionNotInitialized) {
		err = encryptiontest.Initialize(t.Context(), log, clock, db)
		// Another test or package can set it up between the check and here, that's
		// fine since every test uses the same key.
		if !errors.Is(err, encryption.ErrEncryptionAlreadyInitialized) {
			require.NoError(t, err, "must be able to set up encryption")
		}

		keyring, err = encryption.Start(
			t.Context(),
			log,
			clock,
			configuration,
			db,
			encryption.Bootstrap{},
		)
	}
	require.NoError(t, err, "must be able to start encryption with encryptiontest.SecretboxKey, if the test database was set up with a different key it needs to be recreated")

	return keyring
}
