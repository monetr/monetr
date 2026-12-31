package encryption_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitialize(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		var delivered []string
		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(_ context.Context, secret string) error {
				delivered = append(delivered, secret)
				return nil
			},
		)
		assert.NoError(t, err, "should initialize encryption")
		require.Len(t, delivered, 1, "must deliver the secret exactly once")
		assert.True(t, strings.HasPrefix(delivered[0], encryption.SecretboxKeyPrefix), "secret should be in its encoded form")

		result, err := encryption.CurrentSecretboxKey(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
					Secretbox: config.Secretbox{
						Secret: &delivered[0],
					},
				},
			},
			db,
		)
		assert.NoError(t, err, "should be able to read the current secretbox key")
		assert.Equal(t, delivered[0], result, "current secretbox key should be the delivered one")
	})

	t.Run("already initialized", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		fixtures.GivenIHaveEncryption(t, clock)

		var deliveries int
		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(_ context.Context, _ string) error {
				deliveries++
				return nil
			},
		)
		assert.EqualError(t, err, "envelope encryption has already been set up")
		assert.Zero(t, deliveries, "should not deliver a secret when encryption is already set up")
	})

	t.Run("deliver fails", func(t *testing.T) {
		t.Parallel()

		// Delivery runs inside the setup transaction, if the secret can't be
		// given to the user then none of the keys can be committed.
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
			func(_ context.Context, _ string) error {
				return errors.New("disk is full")
			},
		)
		assert.EqualError(t, err, "failed to deliver secretbox key: disk is full")

		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
				},
			},
			db,
			encryption.Bootstrap{},
		)
		assert.EqualError(t, err, "envelope encryption has not been set up")
		assert.Nil(t, keyring, "should not return a keyring")

		count, err := db.NewSelect().Model(&models.RootKey{}).Count(t.Context())
		assert.NoError(t, err, "must be able to count root keys")
		assert.Zero(t, count, "no root keys should have been committed")
	})

	t.Run("concurrent", func(t *testing.T) {
		t.Parallel()

		// Multiple servers can start with --init-encryption at the same time, the
		// setup lock makes sure only one of them actually sets up encryption.
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		var deliveries atomic.Int32
		results := make([]error, 2)
		var wg sync.WaitGroup
		for i := range results {
			wg.Go(func() {
				results[i] = encryption.Initialize(
					t.Context(),
					log,
					clock,
					config.Encryption{
						Kind: string(models.RootKeyKindSecretBox),
					},
					db,
					func(_ context.Context, _ string) error {
						deliveries.Add(1)
						return nil
					},
				)
			})
		}
		wg.Wait()

		assert.EqualValues(t, 1, deliveries.Load(), "should only deliver one secret")
		var failures []error
		for _, err := range results {
			if err != nil {
				failures = append(failures, err)
			}
		}
		require.Len(t, failures, 1, "exactly one server should fail to set up encryption")
		assert.EqualError(t, failures[0], "envelope encryption has already been set up")

		count, err := db.NewSelect().Model(&models.RootKey{}).Count(t.Context())
		assert.NoError(t, err, "must be able to count root keys")
		assert.EqualValues(t, 1, count, "only one root key should have been committed")
	})

	t.Run("secret and path both set", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		secret := encryption.GenerateSecretboxKey().Encode()
		path := filepath.Join(t.TempDir(), "secret.key")
		var deliveries int
		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
				Secretbox: config.Secretbox{
					Secret: &secret,
					Path:   &path,
				},
			},
			db,
			func(_ context.Context, _ string) error {
				deliveries++
				return nil
			},
		)
		assert.EqualError(t, err, "set only one of encryption.secretbox.secret or encryption.secretbox.path")
		assert.Zero(t, deliveries, "should not deliver a secret for a config that can never start")
	})
}

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("not initialized", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
				},
			},
			db,
			encryption.Bootstrap{},
		)
		assert.EqualError(t, err, "envelope encryption has not been set up")
		assert.Nil(t, keyring, "should not return a keyring")
	})

	t.Run("initialize with path", func(t *testing.T) {
		t.Parallel()

		// This is what serve --init-encryption does with secretbox, the secret is
		// written to the configured path and then loaded back from it.
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		path := filepath.Join(t.TempDir(), "encryption", "secret.key")
		configuration := config.Configuration{
			Encryption: config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
				Secretbox: config.Secretbox{
					Path: &path,
				},
			},
		}
		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			configuration,
			db,
			encryption.Bootstrap{
				Initialize: true,
				DeliverSecret: func(_ context.Context, secret string) error {
					return encryption.WriteSecretboxKeyFile(path, secret)
				},
			},
		)
		assert.NoError(t, err, "should set up encryption and start")
		assert.NotNil(t, keyring, "should return a keyring")

		info, err := os.Stat(path)
		require.NoError(t, err, "must be able to stat the secret key file")
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "secret key file should only be readable by the owner")

		contents, err := os.ReadFile(path)
		assert.NoError(t, err, "must be able to read the secret key file")
		result, err := encryption.CurrentSecretboxKey(
			t.Context(),
			log,
			clock,
			configuration,
			db,
		)
		assert.NoError(t, err, "should be able to read the current secretbox key")
		assert.Equal(t, string(contents), result, "secret key file should have the current secretbox key")
	})

	t.Run("wrong secret", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		fixtures.GivenIHaveEncryption(t, clock)

		repo := repository.NewEncryptionRepository(log, clock, db)
		rootKey, err := repo.GetRootKey(t.Context())
		require.NoError(t, err, "must be able to read the root key")
		secretboxKey, err := repo.GetSecretboxKey(t.Context())
		require.NoError(t, err, "must be able to read the secretbox key")

		secret := encryption.GenerateSecretboxKey().Encode()
		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
					Secretbox: config.Secretbox{
						Secret: &secret,
					},
				},
			},
			db,
			encryption.Bootstrap{},
		)
		assert.EqualError(
			t,
			err,
			"failed to decrypt the current secretbox key "+string(secretboxKey.SecretboxKeyId)+
				" with the configured secretbox key: failed to unwrap data key: root key "+
				string(rootKey.RootKeyId)+" is not wrapped by the configured secretbox key, "+
				"configure a key that wraps it or re-wrap the root key",
		)
		assert.Nil(t, keyring, "should not return a keyring")
	})

	t.Run("wrong root key fingerprint", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		var secret string
		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(_ context.Context, delivered string) error {
				secret = delivered
				return nil
			},
		)
		assert.NoError(t, err, "must be able to initialize encryption")

		repo := repository.NewEncryptionRepository(log, clock, db)
		rootKey, err := repo.GetRootKey(t.Context())
		require.NoError(t, err, "must be able to read the root key")
		secretboxKey, err := repo.GetSecretboxKey(t.Context())
		require.NoError(t, err, "must be able to read the secretbox key")

		_, err = db.NewUpdate().
			Model(rootKey).
			Set(`"fingerprint" = ?`, "not the fingerprint").
			WherePK().
			Exec(t.Context())
		assert.NoError(t, err, "must be able to change the stored fingerprint")

		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
					Secretbox: config.Secretbox{
						Secret: &secret,
					},
				},
			},
			db,
			encryption.Bootstrap{},
		)
		assert.EqualError(
			t,
			err,
			"failed to decrypt the current secretbox key "+string(secretboxKey.SecretboxKeyId)+
				" with the configured secretbox key: failed to unwrap data key: root key "+
				string(rootKey.RootKeyId)+" does not match its fingerprint",
		)
		assert.Nil(t, keyring, "should not return a keyring")
	})

	t.Run("key file with newline", func(t *testing.T) {
		t.Parallel()

		// Most editors and echo add a trailing newline, the key should still load.
		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		var secret string
		err := encryption.Initialize(
			t.Context(),
			log,
			clock,
			config.Encryption{
				Kind: string(models.RootKeyKindSecretBox),
			},
			db,
			func(_ context.Context, delivered string) error {
				secret = delivered
				return nil
			},
		)
		assert.NoError(t, err, "must be able to initialize encryption")

		path := filepath.Join(t.TempDir(), "secret.key")
		require.NoError(t, os.WriteFile(path, []byte(secret+"\n"), 0o600), "must be able to write the secret key file")

		keyring, err := encryption.Start(
			t.Context(),
			log,
			clock,
			config.Configuration{
				Encryption: config.Encryption{
					Kind: string(models.RootKeyKindSecretBox),
					Secretbox: config.Secretbox{
						Path: &path,
					},
				},
			},
			db,
			encryption.Bootstrap{},
		)
		assert.NoError(t, err, "should start with a trailing newline in the key file")
		assert.NotNil(t, keyring, "should return a keyring")
	})
}

func TestReset(t *testing.T) {
	t.Parallel()

	t.Run("nothing encrypted", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		fixtures.GivenIHaveEncryption(t, clock)

		err := encryption.Reset(t.Context(), log, clock, db, "")
		assert.NoError(t, err, "should reset encryption when nothing is encrypted")

		for _, model := range []any{
			new(models.SecretboxKey),
			new(models.KeyEncryptionKey),
			new(models.RootKey),
		} {
			count, err := db.NewSelect().Model(model).Count(t.Context())
			assert.NoError(t, err, "must be able to count keys")
			assert.Zero(t, count, "all keys should have been removed")
		}

		err = encryption.Initialize(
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
		assert.NoError(t, err, "should be able to set up encryption again after a reset")
	})

	t.Run("something encrypted", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)
		keyring := fixtures.GivenIHaveEncryption(t, clock)
		login, _ := fixtures.GivenIHaveLogin(t, clock)
		_, _, err := repository.NewSecurityRepository(db, clock, keyring).
			SetupTOTP(t.Context(), login.LoginId)
		require.NoError(t, err, "must be able to set up TOTP with encryption")

		err = encryption.Reset(t.Context(), log, clock, db, "")
		assert.EqualError(t, err, "cannot reset encryption, data is still encrypted with these keys (logins: 1)")

		for _, model := range []any{
			new(models.SecretboxKey),
			new(models.KeyEncryptionKey),
			new(models.RootKey),
		} {
			count, err := db.NewSelect().Model(model).Count(t.Context())
			assert.NoError(t, err, "must be able to count keys")
			assert.EqualValues(t, 1, count, "no keys should have been removed")
		}
	})

	t.Run("not initialized", func(t *testing.T) {
		t.Parallel()

		clock := clock.NewMock()
		log := testutils.GetLog(t)
		db := testutils.GetPgDatabase(t, testutils.IsolatedDatabase)

		err := encryption.Reset(t.Context(), log, clock, db, "")
		assert.EqualError(t, err, "envelope encryption has not been set up")
	})
}

func TestParseSecretboxKey(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		key := encryption.GenerateSecretboxKey()

		result, err := encryption.ParseSecretboxKey(key.Encode())
		assert.NoError(t, err, "should parse an encoded key")
		assert.Equal(t, key, result, "parsed key should match the generated one")
	})

	t.Run("bad prefix", func(t *testing.T) {
		t.Parallel()

		result, err := encryption.ParseSecretboxKey("abcdefg")
		assert.EqualError(t, err, "secret key must start with monetr_sbk_")
		assert.Zero(t, result, "should not return a key")
	})

	t.Run("wrong length", func(t *testing.T) {
		t.Parallel()

		result, err := encryption.ParseSecretboxKey("monetr_sbk_aaaa")
		assert.EqualError(t, err, "secret key must be 32 bytes, got 2")
		assert.Zero(t, result, "should not return a key")
	})
}

func TestSecretboxKey_String(t *testing.T) {
	t.Parallel()

	// A secretbox key passed to a logger or fmt by mistake must not print the
	// key itself.
	key := encryption.GenerateSecretboxKey()
	assert.Equal(t, "monetr_sbk_[redacted]", key.String(), "string form should be redacted")
	assert.NotEqual(t, key.Encode(), key.String(), "string form should not be the encoded key")
}

func TestWriteSecretboxKeyFile(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "encryption", "secret.key")
		secret := encryption.GenerateSecretboxKey().Encode()

		err := encryption.WriteSecretboxKeyFile(path, secret)
		assert.NoError(t, err, "should write the secret key file")

		info, err := os.Stat(path)
		require.NoError(t, err, "must be able to stat the secret key file")
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "secret key file should only be readable by the owner")

		contents, err := os.ReadFile(path)
		assert.NoError(t, err, "must be able to read the secret key file")
		assert.Equal(t, secret, string(contents), "secret key file should have the secret")
	})

	t.Run("already exists", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "secret.key")
		original := encryption.GenerateSecretboxKey().Encode()
		require.NoError(t, encryption.WriteSecretboxKeyFile(path, original), "must be able to write the first secret")

		err := encryption.WriteSecretboxKeyFile(path, encryption.GenerateSecretboxKey().Encode())
		assert.EqualError(t, err, "secret key file "+path+" already exists, refusing to overwrite it")

		contents, err := os.ReadFile(path)
		assert.NoError(t, err, "must be able to read the secret key file")
		assert.Equal(t, original, string(contents), "original secret should not be overwritten")
	})
}
