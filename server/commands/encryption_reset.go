package commands

import (
	"strings"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/encryption"
	"github.com/monetr/monetr/server/logging"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func encryptionReset(parent *cobra.Command) {
	var arguments struct {
		Confirm                bool
		DiscardEncryptedCopies string
	}

	command := &cobra.Command{
		Use:   "reset",
		Short: "Removes monetr's encryption keys so encryption can be set up again.",
		Long: strings.Join([]string{
			"Removes monetr's encryption keys from the database so encryption can be",
			"set up again. This is for when the secretbox key was lost. If anything is",
			"still encrypted with the keys then nothing is removed and this fails,",
			"even with --yes-i-really-mean-it. While monetr still keeps an unencrypted",
			"copy of that data the encrypted copies can be discarded first with",
			"--discard-encrypted-copies, the error tells you the value to use.",
			"Stop monetr before running this.",
		}, " "),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !arguments.Confirm {
				return errors.New("this removes monetr's encryption keys from the database, pass --yes-i-really-mean-it to continue")
			}

			clock := clock.New()
			configuration := config.LoadConfiguration()
			// Never migrate from here, a database that hasn't been migrated has no
			// keys to reset.
			configuration.PostgreSQL.Migrate = false
			log := logging.NewLoggerWithConfig(configuration.Logging)

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				log.Error("failed to setup database connection", "err", err)
				return err
			}
			defer db.Close()

			err = encryption.Reset(
				cmd.Context(),
				log,
				clock,
				db,
				arguments.DiscardEncryptedCopies,
			)
			var encrypted *encryption.EncryptedDataError
			switch {
			case errors.Is(err, encryption.ErrEncryptionNotInitialized):
				return errors.New("encryption has not been set up, there is nothing to reset")
			case errors.As(err, &encrypted) && arguments.DiscardEncryptedCopies == "":
				return errors.New(strings.Join([]string{
					err.Error() + ".",
					"",
					"monetr still keeps an unencrypted copy of this data. If you lost the",
					"secretbox key you can discard the encrypted copies and set encryption",
					"up again. Stop every monetr server first, then run:",
					"",
					"  monetr encryption reset --yes-i-really-mean-it --discard-encrypted-copies=" + encrypted.SecretboxKeyId.String(),
					"",
					"This option will be removed in a future release, once monetr no longer",
					"keeps the unencrypted copies.",
				}, "\n"))
			case errors.As(err, &encrypted):
				return errors.New(err.Error() + ". These rows don't have an unencrypted copy to fall back on, so nothing was removed.")
			case err != nil:
				return err
			}

			log.InfoContext(cmd.Context(), "encryption keys have been removed, encryption can be set up again")
			return nil
		},
	}

	command.PersistentFlags().BoolVar(&arguments.Confirm, "yes-i-really-mean-it", false, "Confirms that the encryption keys should be removed. Defaults to: false")
	command.PersistentFlags().StringVar(&arguments.DiscardEncryptedCopies, "discard-encrypted-copies", "", "Discards the encrypted copies of data that monetr still has an unencrypted copy of before removing the keys. Must be this database's secretbox key ID, which the reset prints when it is needed.")

	parent.AddCommand(command)
}
