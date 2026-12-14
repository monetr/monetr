package commands

import (
	"fmt"
	"strings"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/cache"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/controller"
	"github.com/monetr/monetr/server/database"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/repository"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func adminLoginResetTOTPAttempts(parent *cobra.Command) {
	var arguments struct {
		LoginID string
		Email   string
	}
	command := &cobra.Command{
		Use:   "login:reset-totp-attempts",
		Short: "Clear the failed TOTP attempts for a login so they can try again right away.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()

			configuration := config.LoadConfiguration()
			log := logging.NewLoggerWithConfig(configuration.Logging)
			if configFileName := configuration.GetConfigFileName(); configFileName != "" {
				log.Info("config file loaded", "config", configFileName)
			}

			// With the in memory cache the attempts only live inside the running
			// server, there is nothing we can reach from here. This is the same
			// fallback that cache.GetCache uses when the kind is not set.
			kind := strings.ToLower(configuration.Cache.Kind)
			if kind == "memory" || (kind == "" && !configuration.Redis.Enabled) {
				fmt.Println("monetr is using the in memory cache, TOTP attempts only live inside the running server process.")
				fmt.Println("Restart monetr to clear them.")
				return nil
			}

			db, err := database.GetDatabase(log, configuration)
			if err != nil {
				log.Error("failed to establish database connection", "err", err)
				return err
			}
			defer db.Close()

			clock := clock.New()
			repo := repository.NewUnauthenticatedRepository(clock, db)

			login, err := resolveLoginForReset(
				ctx,
				db,
				repo,
				arguments.LoginID,
				arguments.Email,
			)
			if err != nil {
				return err
			}

			dataCache, err := cache.GetCache(ctx, log, clock, configuration)
			if err != nil {
				log.Error("failed to setup cache", "err", err)
				return err
			}
			defer dataCache.Close()

			attemptsKey, hourlyAttemptsKey := controller.MultifactorAttemptKeys(
				login.LoginId,
				clock.Now(),
			)
			if err := dataCache.Delete(ctx, attemptsKey); err != nil {
				return errors.Wrap(err, "failed to reset totp attempts")
			}

			if err := dataCache.Delete(ctx, hourlyAttemptsKey); err != nil {
				return errors.Wrap(err, "failed to reset totp attempts")
			}

			fmt.Println("TOTP attempts have been reset for login:", login.LoginId, fmt.Sprintf("(%s)", login.Email))
			return nil
		},
	}

	command.PersistentFlags().StringVar(&arguments.LoginID, "login-id", "", "The login ID (like lgn_...) of the login to reset.")
	command.PersistentFlags().StringVar(&arguments.Email, "email", "", "The email address of the login to reset.")
	command.MarkFlagsMutuallyExclusive("login-id", "email")
	command.MarkFlagsOneRequired("login-id", "email")

	parent.AddCommand(command)
}
