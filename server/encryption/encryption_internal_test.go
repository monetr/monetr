package encryption

import (
	"testing"

	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/chacha20poly1305"
)

func TestUnseal(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		key := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")
		expected := []byte("fedcba9876543210fedcba9876543210")

		sealed, err := seal(key, expected, aad)
		assert.NoError(t, err, "must be able to seal the key")

		result, err := unseal(key, sealed, aad)
		assert.NoError(t, err, "should unseal with the same key and aad")
		assert.Equal(t, expected, result, "unsealed key should match the original")
	})

	t.Run("wrong key", func(t *testing.T) {
		key := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")

		sealed, err := seal(key, []byte("fedcba9876543210fedcba9876543210"), aad)
		assert.NoError(t, err, "must be able to seal the key")

		result, err := unseal([]byte("abcdef0123456789abcdef0123456789"), sealed, aad)
		assert.EqualError(t, err, "failed to unwrap key, wrong key or tampered data")
		assert.Nil(t, result, "should not return a key")
	})

	t.Run("wrong aad", func(t *testing.T) {
		// The AAD is the row the key belongs to, a sealed key moved onto another
		// row should not open even with the right key.
		key := []byte("0123456789abcdef0123456789abcdef")

		sealed, err := seal(
			key,
			[]byte("fedcba9876543210fedcba9876543210"),
			[]byte("aad://root_keys?root_key_id=rtk_original"),
		)
		assert.NoError(t, err, "must be able to seal the key")

		result, err := unseal(
			key,
			sealed,
			[]byte("aad://root_keys?root_key_id=rtk_other"),
		)
		assert.EqualError(t, err, "failed to unwrap key, wrong key or tampered data")
		assert.Nil(t, result, "should not return a key")
	})

	t.Run("tampered", func(t *testing.T) {
		key := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")

		sealed, err := seal(key, []byte("fedcba9876543210fedcba9876543210"), aad)
		assert.NoError(t, err, "must be able to seal the key")

		raw, err := models.EncryptionEncoding.DecodeString(sealed)
		assert.NoError(t, err, "must be able to decode the sealed key")
		raw[len(raw)-1] ^= 1

		result, err := unseal(key, models.EncryptionEncoding.EncodeToString(raw), aad)
		assert.EqualError(t, err, "failed to unwrap key, wrong key or tampered data")
		assert.Nil(t, result, "should not return a key")
	})

	t.Run("truncated", func(t *testing.T) {
		key := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")

		sealed, err := seal(key, []byte("fedcba9876543210fedcba9876543210"), aad)
		assert.NoError(t, err, "must be able to seal the key")

		// Keep the nonce and drop everything after it.
		raw, err := models.EncryptionEncoding.DecodeString(sealed)
		assert.NoError(t, err, "must be able to decode the sealed key")
		raw = raw[:chacha20poly1305.NonceSizeX]

		result, err := unseal(key, models.EncryptionEncoding.EncodeToString(raw), aad)
		assert.EqualError(t, err, "sealed key is truncated")
		assert.Nil(t, result, "should not return a key")
	})
}

func TestUnsealDataKey(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		kek := []byte("0123456789abcdef0123456789abcdef")
		kekId := models.ID[models.KeyEncryptionKey]("kek_original")
		expected := []byte("fedcba9876543210fedcba9876543210")

		wrapped, err := sealDataKey(kek, kekId, expected)
		assert.NoError(t, err, "must be able to wrap the data key")

		result, err := unsealDataKey(kek, kekId, wrapped)
		assert.NoError(t, err, "should unwrap with the same KEK")
		assert.Equal(t, expected, result, "unwrapped data key should match the original")
	})

	t.Run("wrong key", func(t *testing.T) {
		kekId := models.ID[models.KeyEncryptionKey]("kek_original")

		wrapped, err := sealDataKey(
			[]byte("0123456789abcdef0123456789abcdef"),
			kekId,
			[]byte("fedcba9876543210fedcba9876543210"),
		)
		assert.NoError(t, err, "must be able to wrap the data key")

		result, err := unsealDataKey(
			[]byte("abcdef0123456789abcdef0123456789"),
			kekId,
			wrapped,
		)
		assert.EqualError(t, err, "failed to unwrap data key with KEK kek_original, wrong key or tampered data")
		assert.Nil(t, result, "should not return a data key")
	})

	t.Run("wrong key encryption key id", func(t *testing.T) {
		// The KEK ID is the AAD for a wrapped data key. If the row is relabeled to
		// point at another KEK then it should not open, even when the raw key is
		// the same.
		kek := []byte("0123456789abcdef0123456789abcdef")

		wrapped, err := sealDataKey(
			kek,
			models.ID[models.KeyEncryptionKey]("kek_original"),
			[]byte("fedcba9876543210fedcba9876543210"),
		)
		assert.NoError(t, err, "must be able to wrap the data key")

		result, err := unsealDataKey(
			kek,
			models.ID[models.KeyEncryptionKey]("kek_other"),
			wrapped,
		)
		assert.EqualError(t, err, "failed to unwrap data key with KEK kek_other, wrong key or tampered data")
		assert.Nil(t, result, "should not return a data key")
	})

	t.Run("tampered", func(t *testing.T) {
		kek := []byte("0123456789abcdef0123456789abcdef")
		kekId := models.ID[models.KeyEncryptionKey]("kek_original")

		wrapped, err := sealDataKey(kek, kekId, []byte("fedcba9876543210fedcba9876543210"))
		assert.NoError(t, err, "must be able to wrap the data key")
		wrapped[len(wrapped)-1] ^= 1

		result, err := unsealDataKey(kek, kekId, wrapped)
		assert.EqualError(t, err, "failed to unwrap data key with KEK kek_original, wrong key or tampered data")
		assert.Nil(t, result, "should not return a data key")
	})

	t.Run("truncated", func(t *testing.T) {
		kek := []byte("0123456789abcdef0123456789abcdef")
		kekId := models.ID[models.KeyEncryptionKey]("kek_original")

		wrapped, err := sealDataKey(kek, kekId, []byte("fedcba9876543210fedcba9876543210"))
		assert.NoError(t, err, "must be able to wrap the data key")

		// Keep the nonce and drop everything after it.
		result, err := unsealDataKey(kek, kekId, wrapped[:chacha20poly1305.NonceSizeX])
		assert.EqualError(t, err, "wrapped data key is truncated")
		assert.Nil(t, result, "should not return a data key")
	})
}
