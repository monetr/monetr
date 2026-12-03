// Package encryptiontest sets up encryption with a fixed secretbox key so tests
// can share a single database. The key is public, never use this package
// outside of tests.
package encryptiontest

import (
	"context"
	"log/slog"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	// The encryption package sets encryptionseed.Initialize when it is loaded.
	_ "github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/internal/encryptionseed"
	"github.com/monetr/monetr/server/models"
	"github.com/uptrace/bun"
)

// SecretboxKey is the secretbox key every test database is set up with. It is
// committed to the repository, so nothing encrypted with it is secret.
const SecretboxKey = "monetr_sbk_m2jumezjk344y2ktqkqvqzbqpxwz2lmryq4sfpzwyk44ljjanxuq"

// Initialize sets up encryption on db with SecretboxKey. It behaves exactly
// like encryption.Initialize, including returning
// encryption.ErrEncryptionAlreadyInitialized if db already has encryption set
// up.
func Initialize(
	ctx context.Context,
	log *slog.Logger,
	clock clock.Clock,
	db *bun.DB,
) error {
	return encryptionseed.Initialize(ctx, log, clock, db, SecretboxKey)
}

// Configuration returns the encryption configuration that unseals a database
// set up by Initialize.
func Configuration() config.Encryption {
	secret := SecretboxKey
	return config.Encryption{
		Kind: string(models.RootKeyKindSecretBox),
		Secretbox: config.Secretbox{
			Secret: &secret,
		},
	}
}
