package models_test

import (
	"crypto/ed25519"
	"encoding/base32"
	"strings"
	"testing"
	"time"

	. "github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func TestNewApiKey(t *testing.T) {
	t.Parallel()

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		key, secret, err := NewApiKey()
		require.NoError(t, err, "must be able to generate a new API key")
		require.NotNil(t, key, "generated key must not be nil")

		assert.Len(
			t,
			key.PublicKey,
			ed25519.PublicKeySize,
			"the stored key should be an ed25519 public key",
		)

		// The secret is the base32 encoded private key seed, and it should be lower
		// case so that it is easier to read and copy.
		assert.Equal(
			t,
			strings.ToLower(secret),
			secret,
			"the encoded secret should be lower case",
		)
		assert.NotContains(
			t,
			secret,
			"=",
			"the secret should not contain base32 padding characters",
		)

		// A freshly generated key does not have an Id or timestamps yet, those are
		// assigned by the BeforeInsert hook when it is persisted.
		assert.True(
			t,
			key.ApiKeyId.IsZero(),
			"a new key should not have an Id yet",
		)
	})

	t.Run("keys are unique", func(t *testing.T) {
		t.Parallel()

		keyA, secretA, err := NewApiKey()
		require.NoError(t, err, "must be able to generate the first API key")
		keyB, secretB, err := NewApiKey()
		require.NoError(t, err, "must be able to generate the second API key")

		assert.NotEqual(
			t,
			secretA,
			secretB,
			"two generated secrets must not match",
		)
		assert.NotEqual(
			t,
			keyA.PublicKey,
			keyB.PublicKey,
			"two generated public keys must not match",
		)
	})
}

func TestApiKey_Verify(t *testing.T) {
	t.Parallel()

	// newKey generates a key and assigns it an Id, mimicking what the database
	// would do on insert. It takes the subtest's own *testing.T so that a failed
	// require targets the correct test goroutine.
	newKey := func(t *testing.T) (*ApiKey, string) {
		key, secret, err := NewApiKey()
		require.NoError(t, err, "must be able to generate a new API key")
		key.ApiKeyId = NewID[ApiKey]()
		return key, secret
	}

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()

		key, secret := newKey(t)
		assert.True(
			t,
			key.Verify(key.ApiKeyId, secret),
			"the issued secret must verify against its own key",
		)
	})

	t.Run("mismatched key Id", func(t *testing.T) {
		t.Parallel()

		key, secret := newKey(t)
		assert.False(
			t,
			key.Verify(NewID[ApiKey](), secret),
			"a secret must not verify against the wrong key Id",
		)
	})

	t.Run("secret from a different key", func(t *testing.T) {
		t.Parallel()

		key, _ := newKey(t)
		_, otherSecret := newKey(t)
		assert.False(
			t,
			key.Verify(key.ApiKeyId, otherSecret),
			"another key's secret must not verify",
		)
	})

	t.Run("empty secret", func(t *testing.T) {
		t.Parallel()

		key, _ := newKey(t)
		assert.False(
			t,
			key.Verify(key.ApiKeyId, ""),
			"an empty secret must not verify",
		)
	})

	t.Run("secret is not valid base32", func(t *testing.T) {
		t.Parallel()

		key, _ := newKey(t)
		secret := "this is not base32!"
		assert.False(
			t,
			key.Verify(key.ApiKeyId, secret),
			"a secret that is not valid base32 must not verify",
		)
	})

	t.Run("uppercase secret still verifies", func(t *testing.T) {
		t.Parallel()

		key, secret := newKey(t)
		shouty := strings.ToUpper(secret)
		assert.True(
			t,
			key.Verify(key.ApiKeyId, shouty),
			"the secret should be case insensitive",
		)
	})

	t.Run(
		"only the canonical encoding of the seed verifies",
		func(t *testing.T) {
			t.Parallel()

			// 52 base32 characters carry 260 bits but an ed25519 seed is only 256, so
			// the final character has 4 bits that the decoder throws away. Without a
			// canonicalization check, all 16 spellings of that last character decode to
			// the same seed and verify against this key. Sweep the entire alphabet over
			// the last character, exactly one of them (the issued one) may verify.
			const alphabet = "abcdefghijklmnopqrstuvwxyz234567"

			key, secret := newKey(t)
			require.Len(
				t,
				secret,
				52,
				"an encoded ed25519 seed should be 52 base32 characters",
			)

			verified := make([]string, 0, 1)
			for _, char := range alphabet {
				candidate := secret[:len(secret)-1] + string(char)
				if key.Verify(key.ApiKeyId, candidate) {
					verified = append(verified, candidate)
				}
			}

			assert.Equal(
				t,
				[]string{secret},
				verified,
				"only the issued secret may verify, no other spelling of its final character",
			)
		},
	)

	t.Run("seed is the wrong length", func(t *testing.T) {
		t.Parallel()

		key, _ := newKey(t)
		// A perfectly valid (unpadded) base32 string, but it decodes to 16 bytes
		// instead of the 32 byte ed25519 seed size.
		shortSeed := base32.StdEncoding.WithPadding(base32.NoPadding).
			EncodeToString(make([]byte, 16))
		secret := strings.ToLower(shortSeed)
		assert.False(
			t,
			key.Verify(key.ApiKeyId, secret),
			"a seed that is not the ed25519 seed size must not verify",
		)
	})
}

func TestApiKey_BeforeInsert(t *testing.T) {
	t.Parallel()

	t.Run("assigns an id and timestamps", func(t *testing.T) {
		t.Parallel()

		key := &ApiKey{}
		require.True(
			t,
			key.ApiKeyId.IsZero(),
			"the key should not have an Id before insert",
		)

		err := key.BeforeAppendModel(t.Context(), (*bun.InsertQuery)(nil))
		require.NoError(t, err, "before insert should not return an error")

		assert.False(
			t,
			key.ApiKeyId.IsZero(),
			"an Id should have been assigned",
		)
		assert.True(
			t,
			strings.HasPrefix(key.ApiKeyId.String(), string(ApiKeyIDKind)),
			"the assigned Id should have the api key prefix",
		)
		assert.False(
			t,
			key.CreatedAt.IsZero(),
			"created at should have been set",
		)
		assert.False(
			t,
			key.UpdatedAt.IsZero(),
			"updated at should have been set",
		)
	})

	t.Run("preserves an existing id and created at", func(t *testing.T) {
		t.Parallel()

		existingId := NewID[ApiKey]()
		existingCreatedAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		key := &ApiKey{
			ApiKeyId:  existingId,
			CreatedAt: existingCreatedAt,
		}

		err := key.BeforeAppendModel(t.Context(), (*bun.InsertQuery)(nil))
		require.NoError(t, err, "before insert should not return an error")

		assert.Equal(
			t,
			existingId,
			key.ApiKeyId,
			"an already assigned Id should be preserved",
		)
		assert.Equal(
			t,
			existingCreatedAt,
			key.CreatedAt,
			"an already set created at should be preserved",
		)
		assert.False(
			t,
			key.UpdatedAt.IsZero(),
			"updated at should still be set",
		)
	})
}

func TestApiKey_BeforeUpdate(t *testing.T) {
	t.Parallel()

	t.Run("sets updated at", func(t *testing.T) {
		t.Parallel()

		key := &ApiKey{}
		require.True(
			t,
			key.UpdatedAt.IsZero(),
			"updated at should be zero before update",
		)

		err := key.BeforeAppendModel(t.Context(), (*bun.UpdateQuery)(nil))
		require.NoError(t, err, "before update should not return an error")

		assert.False(
			t,
			key.UpdatedAt.IsZero(),
			"updated at should have been set",
		)
	})
}

func TestApiKey_IdentityPrefix(t *testing.T) {
	t.Parallel()

	t.Run("matches the id kind", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"key",
			ApiKey{}.IdentityPrefix(),
			"the api key identity prefix should be 'key'",
		)
		assert.Equal(
			t,
			string(ApiKeyIDKind),
			ApiKey{}.IdentityPrefix(),
			"the identity prefix should match the api key id kind",
		)
	})
}
