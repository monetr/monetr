package encryption_test

import (
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyring_UnwrapDataKey(t *testing.T) {
	t.Parallel()

	t.Run("key encryption key copied", func(t *testing.T) {
		t.Parallel()

		// A wrapped KEK is tied to its own ID. If the row is copied to a new ID
		// then the copy should not open, and neither should anything that is
		// pointed at it.
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)

		expected := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://test")
		kekId, wrapped, err := keyring.WrapDataKey(t.Context(), aad, expected)
		assert.NoError(t, err, "must be able to wrap the data key")

		repo := repository.NewEncryptionRepository(log, clock, db)
		original, err := repo.GetKeyEncryptionKeyById(t.Context(), kekId)
		require.NoError(t, err, "must be able to read the original KEK")

		copied := models.KeyEncryptionKey{
			KeyEncryptionKeyId: models.NewID[models.KeyEncryptionKey](),
			RootKeyId:          original.RootKeyId,
			Wrapped:            original.Wrapped,
		}
		err = repo.CreateKeyEncryptionKey(t.Context(), &copied)
		assert.NoError(t, err, "must be able to store the copied KEK")

		result, err := keyring.UnwrapDataKey(t.Context(), kekId, aad, wrapped)
		assert.NoError(t, err, "should still unwrap with the original KEK")
		assert.Equal(t, expected, result, "unwrapped data key should match the original")

		result, err = keyring.UnwrapDataKey(
			t.Context(),
			copied.KeyEncryptionKeyId,
			aad,
			wrapped,
		)
		assert.EqualError(
			t,
			err,
			"failed to unwrap KEK "+string(copied.KeyEncryptionKeyId)+
				": failed to unwrap key, wrong key or tampered data",
		)
		assert.Nil(t, result, "should not return a data key")
	})
}
