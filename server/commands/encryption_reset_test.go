package commands

import (
	"strings"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func TestEncryptionReset(t *testing.T) {
	t.Run("requires confirmation", func(t *testing.T) {
		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		fixtures.GivenIHaveEncryption(t, clock)

		_, err := runCommand(t, db, "encryption", "reset")
		assert.EqualError(t, err, "this removes monetr's encryption keys from the database, pass --yes-i-really-mean-it to continue")
		assert.EqualValues(t, 1, countEncryptionKeys(t, db), "keys should not have been removed")
	})

	t.Run("nothing encrypted", func(t *testing.T) {
		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		fixtures.GivenIHaveEncryption(t, clock)

		_, err := runCommand(t, db, "encryption", "reset", "--yes-i-really-mean-it")
		assert.NoError(t, err, "should reset when nothing is encrypted")
		assert.Zero(t, countEncryptionKeys(t, db), "keys should have been removed")
	})

	t.Run("discards encrypted copies with the printed command", func(t *testing.T) {
		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		link, login := givenIHaveEncryptedData(t, clock, db, keyring)

		_, err := runCommand(t, db, "encryption", "reset", "--yes-i-really-mean-it")
		require.Error(t, err, "should refuse while data is encrypted")
		assert.Contains(t, err.Error(), "(plaid_links: 1, logins: 1)", "should say what is still encrypted")
		assert.Contains(t, err.Error(), "--discard-encrypted-copies="+getSecretboxKeyId(t, db), "should print the value needed to discard")
		assert.EqualValues(t, 1, countEncryptionKeys(t, db), "keys should not have been removed")

		// Run exactly what the error told the user to run.
		var printed string
		for line := range strings.Lines(err.Error()) {
			if strings.HasPrefix(strings.TrimSpace(line), "monetr encryption reset") {
				printed = line
			}
		}
		require.NotEmpty(t, printed, "must print the command to run")
		_, err = runCommand(t, db, strings.Fields(printed)[1:]...)
		assert.NoError(t, err, "the printed command should reset encryption")
		assert.Zero(t, countEncryptionKeys(t, db), "keys should have been removed")

		plaidLink := testutils.MustRetrieve(t, *link.PlaidLink)
		assert.False(t, plaidLink.IsEncrypted(), "the encrypted access token should have been discarded")
		assert.Equal(t, link.PlaidLink.SecretId, plaidLink.SecretId, "the unencrypted access token should be kept")

		updatedLogin := testutils.MustRetrieve(t, login)
		assert.False(t, updatedLogin.IsEncrypted(), "the encrypted TOTP settings should have been discarded")
		assert.Equal(t, login.TOTP, updatedLogin.TOTP, "the unencrypted TOTP secret should be kept")
		assert.Equal(t, login.TOTPRecoveryCodes, updatedLogin.TOTPRecoveryCodes, "the unencrypted recovery codes should be kept")
	})

	t.Run("wrong secretbox key ID", func(t *testing.T) {
		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		link, _ := givenIHaveEncryptedData(t, clock, db, keyring)

		_, err := runCommand(
			t,
			db,
			"encryption", "reset",
			"--yes-i-really-mean-it",
			"--discard-encrypted-copies="+models.NewID[models.SecretboxKey]().String(),
		)
		assert.EqualError(t, err, "cannot discard encrypted copies, the value provided is not this database's secretbox key ID")
		assert.EqualValues(t, 1, countEncryptionKeys(t, db), "keys should not have been removed")
		assert.True(t, testutils.MustRetrieve(t, *link.PlaidLink).IsEncrypted(), "encrypted copies should not have been discarded")
	})

	t.Run("encrypted data without an unencrypted copy", func(t *testing.T) {
		clock := clock.NewMock()
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		link, login := givenIHaveEncryptedData(t, clock, db, keyring)

		// Nothing does this today, but nothing in the schema stops it either.
		_, err := db.NewUpdate().
			Model(&models.Login{}).
			Set(`"totp" = NULL`).
			Where(`"login"."login_id" = ?`, login.LoginId).
			Exec(t.Context())
		require.NoError(t, err, "must be able to remove the unencrypted TOTP secret")

		_, err = runCommand(
			t,
			db,
			"encryption", "reset",
			"--yes-i-really-mean-it",
			"--discard-encrypted-copies="+getSecretboxKeyId(t, db),
		)
		assert.EqualError(t, err, "cannot reset encryption, data is still encrypted with these keys (logins: 1). These rows don't have an unencrypted copy to fall back on, so nothing was removed.")
		assert.EqualValues(t, 1, countEncryptionKeys(t, db), "keys should not have been removed")
		assert.True(t, testutils.MustRetrieve(t, login).IsEncrypted(), "the only copy of the TOTP settings should be kept")
		assert.True(t, testutils.MustRetrieve(t, *link.PlaidLink).IsEncrypted(), "nothing should be discarded if the reset fails")
	})
}

// givenIHaveEncryptedData creates a Plaid link and a login with TOTP that each
// have both an unencrypted and an encrypted copy of their secrets.
func givenIHaveEncryptedData(
	t *testing.T,
	clock clock.Clock,
	db *bun.DB,
	keyring encryption.Encryption,
) (models.Link, models.Login) {
	user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
	link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

	var secret models.Encrypted[models.PlaidLinkSecret]
	aad, err := models.EncryptionAAD(link.PlaidLink)
	require.NoError(t, err, "must be able to build the link AAD")
	require.NoError(t, secret.Encrypt(t.Context(), keyring, aad, models.PlaidLinkSecret{
		AccessToken: "access-token",
	}), "must be able to encrypt the access token")
	require.NoError(t, repository.NewRepositoryFromSession(
		clock,
		user.UserId,
		user.AccountId,
		db,
		testutils.GetLog(t),
	).UpdatePlaidLinkSecret(t.Context(), link.PlaidLink.PlaidLinkId, &secret), "must be able to store the encrypted access token")

	_, _, err = repository.NewSecurityRepository(db, clock, keyring).
		SetupTOTP(t.Context(), user.LoginId)
	require.NoError(t, err, "must be able to set up TOTP with encryption")

	login := testutils.MustRetrieve(t, models.Login{LoginId: user.LoginId})
	require.True(t, login.IsEncrypted(), "TOTP settings must be encrypted")
	require.NotEmpty(t, login.TOTP, "TOTP secret must also be stored unencrypted")

	return link, login
}

func getSecretboxKeyId(t *testing.T, db *bun.DB) string {
	var key models.SecretboxKey
	require.NoError(t, db.NewSelect().Model(&key).Limit(1).Scan(t.Context()), "must be able to read the secretbox key")
	return key.SecretboxKeyId.String()
}

func countEncryptionKeys(t *testing.T, db *bun.DB) int64 {
	count, err := db.NewSelect().Model(new(models.SecretboxKey)).Count(t.Context())
	require.NoError(t, err, "must be able to count secretbox keys")
	return count
}
