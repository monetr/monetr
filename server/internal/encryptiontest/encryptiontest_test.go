package encryptiontest_test

import (
	"context"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/encryptiontest"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
)

func TestInitialize(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		// Keys set up with the test key have to open the same way as keys set up
		// by encryption.Initialize, otherwise tests stop exercising the real
		// encryption path.
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		err := encryptiontest.Initialize(t.Context(), log, clock, db)
		assert.NoError(t, err, "should set up encryption with the test key")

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
		assert.NoError(t, err, "should start with the test key")

		result, err := encryption.CurrentSecretboxKey(
			t.Context(),
			log,
			clock,
			configuration,
			db,
		)
		assert.NoError(t, err, "should be able to read the current secretbox key")
		assert.Equal(t, encryptiontest.SecretboxKey, result, "current secretbox key should be the test key")

		link := models.LunchFlowLink{
			LunchFlowLinkId: models.NewID[models.LunchFlowLink](),
			AccountId:       models.NewID[models.Account](),
		}
		aad, err := models.EncryptionAAD(&link)
		assert.NoError(t, err, "must be able to build the AAD")
		var encrypted models.Encrypted[models.LunchFlowLinkSecret]
		err = encrypted.Encrypt(
			t.Context(),
			keyring,
			aad,
			models.LunchFlowLinkSecret{
				APIKey: "foobar",
			},
		)
		assert.NoError(t, err, "should encrypt with the keyring")
		decrypted, err := encrypted.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt with the keyring")
		assert.Equal(t, "foobar", decrypted.APIKey, "decrypted value should match the original")
	})

	t.Run("twice", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		err := encryptiontest.Initialize(t.Context(), log, clock, db)
		assert.NoError(t, err, "should set up encryption with the test key")

		err = encryptiontest.Initialize(t.Context(), log, clock, db)
		assert.EqualError(t, err, "envelope encryption has already been set up")

		count, err := db.NewSelect().Model(&models.RootKey{}).Count(t.Context())
		assert.NoError(t, err, "must be able to count root keys")
		assert.EqualValues(t, 1, count, "only one root key should have been committed")
	})

	t.Run("after encryption initialize", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(context.Context, string) error {
				return nil
			},
		)
		assert.NoError(t, err, "must be able to initialize encryption")

		err = encryptiontest.Initialize(t.Context(), log, clock, db)
		assert.EqualError(t, err, "envelope encryption has already been set up")
	})

	t.Run("before encryption initialize", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		err := encryptiontest.Initialize(t.Context(), log, clock, db)
		assert.NoError(t, err, "should set up encryption with the test key")

		var deliveries int
		err = encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(context.Context, string) error {
				deliveries++
				return nil
			},
		)
		assert.EqualError(t, err, "envelope encryption has already been set up")
		assert.Zero(t, deliveries, "should not deliver a secret when encryption is already set up")
	})
}
