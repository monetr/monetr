// Package encryptionseed connects encryptiontest to the encryption package's
// setup code, so encryptiontest can set up encryption with its fixed secretbox
// key. Only encryptiontest may use this, everything else has to go through
// encryption.Initialize which always generates its own key.
package encryptionseed

import (
	"context"
	"log/slog"

	"github.com/benbjohnson/clock"
	"github.com/uptrace/bun"
)

// Initialize is set by the encryption package when it is loaded. It sets up
// secretbox encryption on db with the provided encoded secretbox key, the same
// way encryption.Initialize does with a generated one.
var Initialize func(
	ctx context.Context,
	log *slog.Logger,
	clock clock.Clock,
	db *bun.DB,
	secret string,
) error
