package encryption

import (
	"testing"

	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAWSWrapper(t *testing.T) {
	t.Run("temporary credentials", func(t *testing.T) {
		// Temporary credentials are an access key, a secret key and a session
		// token. The KMS rejects the request if the token does not come with it.
		log := testutils.GetLog(t)
		endpoint := GivenIHaveAWSKMS(t)
		wrapper, err := newAWSWrapper(
			t.Context(),
			log,
			config.AWSKMS{
				Region:       "us-east-1",
				AccessKey:    "ASIAMONETR",
				SecretKey:    "secret",
				SessionToken: "token",
				KeyID:        "alias/monetr",
				Endpoint:     &endpoint,
			},
		)
		require.NoError(t, err, "must be able to create the aws wrapper")

		expected := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")
		wrapped, err := wrapper.Wrap(t.Context(), expected, aad)
		assert.NoError(t, err, "should wrap the root key")

		result, err := wrapper.Unwrap(t.Context(), wrapped, aad)
		assert.NoError(t, err, "should unwrap the root key")
		assert.Equal(t, expected, result, "unwrapped root key should match the original")
	})
}

func TestAWSWrapper_Unwrap(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		log := testutils.GetLog(t)
		endpoint := GivenIHaveAWSKMS(t)
		wrapper, err := newAWSWrapper(
			t.Context(),
			log,
			config.AWSKMS{
				Region:    "us-east-1",
				AccessKey: "AKIAMONETR",
				SecretKey: "secret",
				KeyID:     "alias/monetr",
				Endpoint:  &endpoint,
			},
		)
		require.NoError(t, err, "must be able to create the aws wrapper")

		expected := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")
		wrapped, err := wrapper.Wrap(t.Context(), expected, aad)
		assert.NoError(t, err, "should wrap the root key")
		assert.Equal(t, models.RootKeyKindAWS, wrapped.Kind, "should be an aws wrapper")
		assert.Equal(
			t,
			"arn:aws:kms:us-east-1:123456789012:key/monetr",
			wrapped.Reference,
			"should reference the key the alias points to",
		)
		assert.True(t, wrapper.Matches(wrapped), "should match the wrapper it produced")

		result, err := wrapper.Unwrap(t.Context(), wrapped, aad)
		assert.NoError(t, err, "should unwrap the root key")
		assert.Equal(t, expected, result, "unwrapped root key should match the original")
	})

	t.Run("wrong aad", func(t *testing.T) {
		// The AAD is the root key row the wrapper belongs to, a wrapper moved onto
		// another root key should not open.
		log := testutils.GetLog(t)
		endpoint := GivenIHaveAWSKMS(t)
		wrapper, err := newAWSWrapper(
			t.Context(),
			log,
			config.AWSKMS{
				Region:    "us-east-1",
				AccessKey: "AKIAMONETR",
				SecretKey: "secret",
				KeyID:     "alias/monetr",
				Endpoint:  &endpoint,
			},
		)
		require.NoError(t, err, "must be able to create the aws wrapper")

		wrapped, err := wrapper.Wrap(
			t.Context(),
			[]byte("0123456789abcdef0123456789abcdef"),
			[]byte("aad://root_keys?root_key_id=rtk_original"),
		)
		assert.NoError(t, err, "must be able to wrap the root key")

		result, err := wrapper.Unwrap(
			t.Context(),
			wrapped,
			[]byte("aad://root_keys?root_key_id=rtk_other"),
		)
		assert.EqualError(
			t,
			err,
			"KMS failed to unwrap root key: operation error KMS: Decrypt, "+
				"https response error StatusCode: 400, RequestID: , InvalidCiphertextException: ",
		)
		assert.Nil(t, result, "should not return a root key")
	})
}
