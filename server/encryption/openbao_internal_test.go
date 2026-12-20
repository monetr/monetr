package encryption

import (
	"testing"

	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenBaoWrapper_Unwrap(t *testing.T) {
	t.Parallel()

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		log := testutils.GetLog(t)
		wrapper, err := newOpenBaoWrapper(
			t.Context(),
			log,
			config.OpenBaoTransit{
				KeyID:      "monetr",
				AuthMethod: "token",
				Token:      "token",
				Endpoint:   GivenIHaveOpenBaoTransit(t),
			},
		)
		require.NoError(t, err, "must be able to create the openbao wrapper")

		expected := []byte("0123456789abcdef0123456789abcdef")
		aad := []byte("aad://root_keys?root_key_id=rtk_original")
		wrapped, err := wrapper.Wrap(t.Context(), expected, aad)
		assert.NoError(t, err, "should wrap the root key")
		assert.Equal(t, models.RootKeyKindOpenBao, wrapped.Kind, "should be an openbao wrapper")
		assert.Equal(t, "monetr", wrapped.Reference, "should reference the transit key")
		assert.True(t, wrapper.Matches(wrapped), "should match the wrapper it produced")

		result, err := wrapper.Unwrap(t.Context(), wrapped, aad)
		assert.NoError(t, err, "should unwrap the root key")
		assert.Equal(t, expected, result, "unwrapped root key should match the original")
	})

	t.Run("wrong aad", func(t *testing.T) {
		t.Parallel()

		// The AAD is the root key row the wrapper belongs to, a wrapper moved onto
		// another root key should not open.
		log := testutils.GetLog(t)
		endpoint := GivenIHaveOpenBaoTransit(t)
		wrapper, err := newOpenBaoWrapper(
			t.Context(),
			log,
			config.OpenBaoTransit{
				KeyID:      "monetr",
				AuthMethod: "token",
				Token:      "token",
				Endpoint:   endpoint,
			},
		)
		require.NoError(t, err, "must be able to create the openbao wrapper")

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
			"KMS failed to unwrap root key: failed to write secret: Error making API request.\n\n"+
				"URL: PUT "+endpoint+"/v1/transit/decrypt/monetr\n"+
				"Code: 400. Errors:\n\n"+
				"* cipher: message authentication failed",
		)
		assert.Nil(t, result, "should not return a root key")
	})
}
