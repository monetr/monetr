package database

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"runtime"
	"strconv"
	"time"

	"github.com/monetr/monetr/server/certs"
	"github.com/monetr/monetr/server/config"
	"github.com/monetr/monetr/server/logging"
	"github.com/monetr/monetr/server/migrations"
	"github.com/pkg/errors"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func GetDatabase(
	log *slog.Logger,
	configuration config.Configuration,
) (*bun.DB, error) {
	if configuration.IsUsingLegacyPostgreSQL() {
		log.Warn(
			"Config warning! database.postgresql is not configured, please migrate your configuration to the new settings going forward! If you do not migrate your config then this will break in an upcoming release!",
		)
	}

	options := []pgdriver.Option{
		pgdriver.WithNetwork("tcp"),
		pgdriver.WithAddr(net.JoinHostPort(
			configuration.PostgreSQL.Address,
			strconv.Itoa(configuration.PostgreSQL.Port),
		)),
		pgdriver.WithUser(configuration.PostgreSQL.Username),
		pgdriver.WithPassword(configuration.PostgreSQL.Password),
		pgdriver.WithDatabase(configuration.PostgreSQL.Database),
		pgdriver.WithApplicationName("monetr"),
		// go-pg did not apply socket timeouts by default; pgdriver does. Keep
		// the old behavior, long running things like migrations rely on it.
		pgdriver.WithReadTimeout(0),
		pgdriver.WithWriteTimeout(0),
		// No TLS unless it is enabled below.
		pgdriver.WithInsecure(true),
	}

	// If no CA certificate is provided then the server certificate is verified
	// against the system certificate authorities instead.
	if configuration.PostgreSQL.TLS ||
		configuration.PostgreSQL.CACertificatePath != "" ||
		configuration.PostgreSQL.CertificatePath != "" ||
		configuration.PostgreSQL.KeyPath != "" {
		certificates, err := certs.NewFileSource(log, certs.Options{
			CACertificatePath:  configuration.PostgreSQL.CACertificatePath,
			CertificatePath:    configuration.PostgreSQL.CertificatePath,
			KeyPath:            configuration.PostgreSQL.KeyPath,
			ServerName:         configuration.PostgreSQL.Address,
			InsecureSkipVerify: configuration.PostgreSQL.InsecureSkipVerify,
		})
		if err != nil {
			log.ErrorContext(
				context.Background(),
				"failed to load TLS certificates",
				"err",
				err,
			)
			return nil, errors.Wrap(err, "failed to load TLS certificates")
		}
		// The certificates are watched for the lifetime of the process, new
		// connections will pick up rotated certificates without swapping the TLS
		// config.
		if err := certificates.Start(); err != nil {
			return nil, err
		}

		options = append(
			options,
			pgdriver.WithTLSConfig(certificates.ClientConfig()),
		)
	}

	connector := pgdriver.NewConnector(options...)
	sqldb := sql.OpenDB(connector)
	// Mirror go-pg's connection pool defaults.
	sqldb.SetMaxOpenConns(10 * runtime.NumCPU())
	sqldb.SetMaxIdleConns(10 * runtime.NumCPU())
	sqldb.SetConnMaxIdleTime(5 * time.Minute)
	sqldb.SetConnMaxLifetime(9 * time.Minute)

	// If a migration adds a column while an older version of monetr is still
	// running then bun would fail to scan any RETURNING * on that table. This way
	// the columns we don't know about are just ignored.
	db := bun.NewDB(sqldb, pgdialect.New(), bun.WithDiscardUnknownColumns())
	db = db.WithQueryHook(logging.NewPostgresHooks(log))

	if err := db.PingContext(context.Background()); err != nil {
		return db, errors.Wrap(err, "failed to ping postgresql")
	}

	if configuration.PostgreSQL.Migrate {
		log.InfoContext(
			context.Background(),
			"automatic migrations are enabled",
		)
		if err := migrations.RunMigrations(
			context.Background(),
			log,
			db,
		); err != nil {
			return db, err
		}
	}

	return db, nil
}
