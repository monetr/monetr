package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

// runCommand runs monetr's CLI in this process the same way the monetr binary
// does, against the provided test database. Like the command tests in helm and
// kubectl, every run builds a new command tree so flag values can't leak from
// one run to the next. It returns everything cobra printed along with the error
// the command returned. Pass a nil database for commands that don't use one.
//
// The CLI reads its configuration from the environment and viper's global
// state, so the database is passed with t.Setenv. That also means tests that
// use this can't be parallel, t.Setenv fails the test if they are.
func runCommand(t *testing.T, db *bun.DB, args ...string) (string, error) {
	t.Helper()

	// Always pass a config file, otherwise monetr would read a config.yaml from
	// the home directory or /etc/monetr of whoever is running the tests.
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(configPath, nil, 0o600), "must be able to write an empty config file")

	if db != nil {
		var database string
		require.NoError(t, db.NewRaw("SELECT current_database()").Scan(t.Context(), &database), "must be able to get the test database name")
		settings := testutils.GetPgSettings()
		t.Setenv("MONETR_PG_ADDRESS", settings.Address)
		t.Setenv("MONETR_PG_PORT", settings.Port)
		t.Setenv("MONETR_PG_USERNAME", settings.Username)
		t.Setenv("MONETR_PG_PASSWORD", settings.Password)
		t.Setenv("MONETR_PG_DATABASE", database)
	}

	var output bytes.Buffer
	command := NewRootCommand()
	command.SetOut(&output)
	command.SetErr(&output)
	command.SetArgs(append([]string{"--config", configPath}, args...))
	err := command.ExecuteContext(t.Context())
	return output.String(), err
}
