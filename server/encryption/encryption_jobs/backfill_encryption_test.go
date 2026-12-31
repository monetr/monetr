package encryption_jobs_test

import (
	"context"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/encryption/encryption_jobs"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/mockgen"
	"github.com/monetr/monetr/server/internal/mockqueue"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/monetr/monetr/server/secrets"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestBackfillEncryptionCron(t *testing.T) {
	t.Run("encrypts Plaid links", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		expected, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			secrets.NewPlaintextKMS(),
			user.AccountId,
		).Read(t.Context(), link.PlaidLink.SecretId)
		require.NoError(t, err, "must be able to read the access token")

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(secrets.NewPlaintextKMS()).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err = encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		plaidLink := testutils.MustRetrieve(t, *link.PlaidLink)
		assert.True(t, plaidLink.IsEncrypted(), "should store an encrypted access token on the link")
		aad, err := models.EncryptionAAD(&plaidLink)
		require.NoError(t, err, "must be able to build the link AAD")
		result, err := plaidLink.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt the access token")
		assert.Equal(t, expected.Value, result.AccessToken, "decrypted access token should match the secrets table")
	})

	t.Run("encrypts Lunch Flow links", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveALunchFlowLink(t, clock, user)

		expected, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			secrets.NewPlaintextKMS(),
			user.AccountId,
		).Read(t.Context(), link.LunchFlowLink.SecretId)
		require.NoError(t, err, "must be able to read the api key")

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(secrets.NewPlaintextKMS()).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err = encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		lunchFlowLink := testutils.MustRetrieve(t, *link.LunchFlowLink)
		assert.True(t, lunchFlowLink.IsEncrypted(), "should store an encrypted api key on the link")
		aad, err := models.EncryptionAAD(&lunchFlowLink)
		require.NoError(t, err, "must be able to build the link AAD")
		result, err := lunchFlowLink.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt the api key")
		assert.Equal(t, expected.Value, result.APIKey, "decrypted api key should match the secrets table")
	})

	t.Run("encrypts SimpleFIN links", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveASimpleFinLink(t, clock, user)

		expected, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			secrets.NewPlaintextKMS(),
			user.AccountId,
		).Read(t.Context(), link.SimpleFinLink.SecretId)
		require.NoError(t, err, "must be able to read the access url")

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(secrets.NewPlaintextKMS()).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err = encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		simpleFinLink := testutils.MustRetrieve(t, *link.SimpleFinLink)
		assert.True(t, simpleFinLink.IsEncrypted(), "should store an encrypted access url on the link")
		aad, err := models.EncryptionAAD(&simpleFinLink)
		require.NoError(t, err, "must be able to build the link AAD")
		result, err := simpleFinLink.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt the access url")
		assert.Equal(t, expected.Value, result.Secret, "decrypted access url should match the secrets table")
	})

	t.Run("encrypts login TOTP settings", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		login, _ := fixtures.GivenIHaveLogin(t, clock)
		fixtures.GivenIHaveTOTPForLogin(t, clock, &login)
		require.NotEmpty(t, login.TOTP, "login must have a plaintext TOTP secret")
		require.False(t, login.IsEncrypted(), "login must not have encrypted TOTP settings yet")

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(secrets.NewPlaintextKMS()).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err := encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		updated := testutils.MustRetrieve(t, login)
		assert.True(t, updated.IsEncrypted(), "should store encrypted TOTP settings on the login")
		aad, err := models.EncryptionAAD(&updated)
		require.NoError(t, err, "must be able to build the login AAD")
		result, err := updated.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt the TOTP settings")
		assert.Equal(t, login.TOTP, result.TOTP, "decrypted TOTP secret should match the plaintext one")
		assert.Equal(t, login.TOTPRecoveryCodes, result.TOTPRecoveryCodes, "decrypted recovery codes should match the plaintext ones")
	})

	t.Run("will not overwrite a value encrypted while the backfill is running", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		var newer models.Encrypted[models.PlaidLinkSecret]
		aad, err := models.EncryptionAAD(link.PlaidLink)
		require.NoError(t, err, "must be able to build the link AAD")
		require.NoError(t, newer.Encrypt(
			t.Context(),
			keyring,
			aad,
			models.PlaidLinkSecret{
				AccessToken: "newer-access-token",
			},
		), "must be able to encrypt the newer access token")
		repo := repository.NewRepositoryFromSession(clock, user.UserId, user.AccountId, db, log)

		// The backfill reads the old token from the secrets table after it has
		// already selected the link. Store a newer token right then, like a Plaid
		// re-auth that happens while the backfill is running.
		kms := mockgen.NewMockKeyManagement(ctrl)
		kms.EXPECT().
			Decrypt(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, _, _ *string, input string) (string, error) {
				require.NoError(t, repo.UpdatePlaidLinkSecret(
					ctx,
					link.PlaidLink.PlaidLinkId,
					&newer,
				), "must be able to store the newer access token")
				return input, nil
			}).
			Times(1)

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(kms).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err = encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		plaidLink := testutils.MustRetrieve(t, *link.PlaidLink)
		assert.Equal(t, newer.EncryptedData, plaidLink.EncryptedData, "encrypted access token should not be changed")
		result, err := plaidLink.Decrypt(t.Context(), keyring, aad)
		assert.NoError(t, err, "should decrypt the access token")
		assert.Equal(t, "newer-access-token", result.AccessToken, "should still have the newer access token")
	})

	t.Run("skips a link that fails and still encrypts the rest", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		first := fixtures.GivenIHaveAPlaidLink(t, clock, user)
		second := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		// Break the link the backfill will get to first, that way the other one is
		// only encrypted if the backfill keeps going.
		broken, working := first, second
		if second.PlaidLink.PlaidLinkId < first.PlaidLink.PlaidLinkId {
			broken, working = second, first
		}
		brokenSecret, err := repository.NewSecretsRepository(
			log,
			clock,
			db,
			secrets.NewPlaintextKMS(),
			user.AccountId,
		).Read(t.Context(), broken.PlaidLink.SecretId)
		require.NoError(t, err, "must be able to read the broken access token")

		kms := mockgen.NewMockKeyManagement(ctrl)
		kms.EXPECT().
			Decrypt(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, _, _ *string, input string) (string, error) {
				if input == brokenSecret.Value {
					return "", errors.New("kms cannot decrypt this secret")
				}
				return input, nil
			}).
			AnyTimes()

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(kms).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err = encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should not fail the whole backfill because of one link")

		assert.False(t, testutils.MustRetrieve(t, *broken.PlaidLink).IsEncrypted(), "broken link should not be encrypted")
		assert.True(t, testutils.MustRetrieve(t, *working.PlaidLink).IsEncrypted(), "working link should still be encrypted")
	})

	t.Run("encrypts more than one batch of links", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		// The backfill reads 100 rows at a time.
		for range 101 {
			fixtures.GivenIHaveAPlaidLink(t, clock, user)
		}

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Clock().Return(clock).AnyTimes()
		context.EXPECT().DB().Return(db).AnyTimes()
		context.EXPECT().Encryption().Return(keyring).AnyTimes()
		context.EXPECT().KMS().Return(secrets.NewPlaintextKMS()).AnyTimes()
		context.EXPECT().Log().Return(log).AnyTimes()

		err := encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should backfill without an error")

		result, err := db.NewSelect().
			Model(new(models.PlaidLink)).
			Where(`"plaid_link"."key_encryption_key_id" IS NULL`).
			Count(t.Context())
		assert.NoError(t, err, "should count the links that are not encrypted")
		assert.Zero(t, result, "every link should be encrypted")
	})

	t.Run("does nothing when encryption is not set up", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		clock := clock.NewMock()
		testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
		link := fixtures.GivenIHaveAPlaidLink(t, clock, user)

		context := mockgen.NewMockContext(ctrl)
		context.EXPECT().Encryption().Return(nil).AnyTimes()

		err := encryption_jobs.BackfillEncryptionCron(mockqueue.NewMockContext(context))
		assert.NoError(t, err, "should not return an error without encryption")

		assert.False(t, testutils.MustRetrieve(t, *link.PlaidLink).IsEncrypted(), "link should not be encrypted")
	})
}
