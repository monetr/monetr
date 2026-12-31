package models_test

import (
	"testing"

	. "github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncrypted_Encrypt(t *testing.T) {
	t.Parallel()

	keys := NewTestDataKeyWrapper(t)
	link := LunchFlowLink{
		LunchFlowLinkId: NewID[LunchFlowLink](),
		AccountId:       NewID[Account](),
	}
	aad, err := EncryptionAAD(&link)
	assert.NoError(t, err, "must be able to build the AAD")

	var encrypted Encrypted[LunchFlowLinkSecret]
	err = encrypted.Encrypt(
		t.Context(),
		keys,
		aad,
		LunchFlowLinkSecret{
			APIKey: "super secret api key",
		},
	)
	assert.NoError(t, err, "should encrypt without an error")
	assert.True(t, encrypted.IsEncrypted(), "value should be encrypted")
	assert.Equal(t, keys.KeyEncryptionKeyId, encrypted.KeyEncryptionKeyId, "should record the KEK that wrapped the DEK")
	assert.NotContains(t, encrypted.EncryptedData, "super secret api key", "encrypted data should not contain the plaintext")

	result, err := encrypted.Decrypt(t.Context(), keys, aad)
	assert.NoError(t, err, "should decrypt without an error")
	assert.Equal(t, LunchFlowLinkSecret{
		APIKey: "super secret api key",
	}, result, "decrypted value should match the original")
}

func TestEncrypted_Decrypt(t *testing.T) {
	t.Parallel()

	t.Run("not encrypted", func(t *testing.T) {
		t.Parallel()

		keys := NewTestDataKeyWrapper(t)
		var encrypted *Encrypted[LunchFlowLinkSecret]

		result, err := encrypted.Decrypt(t.Context(), keys, []byte("aad"))
		assert.EqualError(t, err, "value has not been encrypted")
		assert.Empty(t, result, "should not return a value")
	})

	t.Run("wrong aad", func(t *testing.T) {
		t.Parallel()

		// The AAD binds an encrypted value to its row, so a value copied onto
		// another row must not decrypt there.
		keys := NewTestDataKeyWrapper(t)
		original := LunchFlowLink{
			LunchFlowLinkId: NewID[LunchFlowLink](),
			AccountId:       NewID[Account](),
		}
		other := LunchFlowLink{
			LunchFlowLinkId: NewID[LunchFlowLink](),
			AccountId:       original.AccountId,
		}
		originalAAD, err := EncryptionAAD(&original)
		assert.NoError(t, err, "must be able to build the original AAD")
		otherAAD, err := EncryptionAAD(&other)
		assert.NoError(t, err, "must be able to build the other AAD")

		var encrypted Encrypted[LunchFlowLinkSecret]
		err = encrypted.Encrypt(
			t.Context(),
			keys,
			originalAAD,
			LunchFlowLinkSecret{
				APIKey: "foobar",
			},
		)
		assert.NoError(t, err, "must be able to encrypt the value")

		result, err := encrypted.Decrypt(t.Context(), keys, otherAAD)
		assert.EqualError(t, err, "failed to decrypt value: chacha20poly1305: message authentication failed")
		assert.Empty(t, result, "should not return a value")
	})

	t.Run("tampered", func(t *testing.T) {
		t.Parallel()

		keys := NewTestDataKeyWrapper(t)
		var encrypted Encrypted[LunchFlowLinkSecret]
		err := encrypted.Encrypt(
			t.Context(),
			keys,
			[]byte("aad"),
			LunchFlowLinkSecret{
				APIKey: "foobar",
			},
		)
		assert.NoError(t, err, "must be able to encrypt the value")

		raw, err := EncryptionEncoding.DecodeString(encrypted.EncryptedData)
		require.NoError(t, err, "must be able to decode the encrypted data")
		// Flip a bit in the authentication tag at the very end of the blob.
		raw[len(raw)-1] ^= 0x01
		encrypted.EncryptedData = EncryptionEncoding.EncodeToString(raw)

		result, err := encrypted.Decrypt(t.Context(), keys, []byte("aad"))
		assert.EqualError(t, err, "failed to decrypt value: chacha20poly1305: message authentication failed")
		assert.Empty(t, result, "should not return a value")
	})

	t.Run("truncated", func(t *testing.T) {
		t.Parallel()

		keys := NewTestDataKeyWrapper(t)
		var encrypted Encrypted[LunchFlowLinkSecret]
		err := encrypted.Encrypt(
			t.Context(),
			keys,
			[]byte("aad"),
			LunchFlowLinkSecret{
				APIKey: "foobar",
			},
		)
		assert.NoError(t, err, "must be able to encrypt the value")

		raw, err := EncryptionEncoding.DecodeString(encrypted.EncryptedData)
		require.NoError(t, err, "must be able to decode the encrypted data")
		encrypted.EncryptedData = EncryptionEncoding.EncodeToString(raw[:20])

		result, err := encrypted.Decrypt(t.Context(), keys, []byte("aad"))
		assert.EqualError(t, err, "encrypted data is truncated")
		assert.Empty(t, result, "should not return a value")
	})

	t.Run("unsupported format", func(t *testing.T) {
		t.Parallel()

		keys := NewTestDataKeyWrapper(t)
		var encrypted Encrypted[LunchFlowLinkSecret]
		err := encrypted.Encrypt(
			t.Context(),
			keys,
			[]byte("aad"),
			LunchFlowLinkSecret{
				APIKey: "foobar",
			},
		)
		assert.NoError(t, err, "must be able to encrypt the value")

		raw, err := EncryptionEncoding.DecodeString(encrypted.EncryptedData)
		require.NoError(t, err, "must be able to decode the encrypted data")
		raw[0] = 0x02
		encrypted.EncryptedData = EncryptionEncoding.EncodeToString(raw)

		result, err := encrypted.Decrypt(t.Context(), keys, []byte("aad"))
		assert.EqualError(t, err, "unsupported encrypted data format: 2")
		assert.Empty(t, result, "should not return a value")
	})

	t.Run("invalid base32", func(t *testing.T) {
		t.Parallel()

		keys := NewTestDataKeyWrapper(t)
		encrypted := Encrypted[LunchFlowLinkSecret]{
			KeyEncryptionKeyId: keys.KeyEncryptionKeyId,
			EncryptedData:      "NOT BASE32!",
		}

		result, err := encrypted.Decrypt(t.Context(), keys, []byte("aad"))
		assert.EqualError(t, err, "encrypted data is not valid base32: illegal base32 data at input byte 0")
		assert.Empty(t, result, "should not return a value")
	})
}

func TestEncryptionAAD(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		link := LunchFlowLink{
			LunchFlowLinkId: NewID[LunchFlowLink](),
			AccountId:       NewID[Account](),
		}

		result, err := EncryptionAAD(&link)
		assert.NoError(t, err, "should build the AAD without an error")
		expected := "aad://lunch_flow_links?account_id=" + string(link.AccountId) +
			"&lunch_flow_link_id=" + string(link.LunchFlowLinkId)
		assert.Equal(t, expected, string(result), "AAD should have the table and every primary key sorted by column")
	})

	t.Run("missing primary key", func(t *testing.T) {
		t.Parallel()

		link := LunchFlowLink{
			LunchFlowLinkId: NewID[LunchFlowLink](),
		}

		result, err := EncryptionAAD(&link)
		assert.EqualError(t, err, "primary key lunch_flow_links.account_id must be set before encrypting")
		assert.Nil(t, result, "should not return an AAD")
	})
}
