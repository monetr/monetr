package fixtures

import (
	"context"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

// GivenIHaveEncryption sets up secretbox encryption on the provided database
// and returns a keyring that encrypts and decrypts with it. Encryption can only
// be set up once per database, so db must be an isolated database.
func GivenIHaveEncryption(
	t *testing.T,
	clock clock.Clock,
	db *bun.DB,
) *encryption.Keyring {
	log := testutils.GetLog(t)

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
	require.NoError(t, err, "must be able to initialize encryption")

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
	require.NoError(t, err, "must be able to start encryption")

	return keyring
}
