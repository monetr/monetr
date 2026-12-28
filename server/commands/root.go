package commands

import "github.com/spf13/cobra"

// NewRootCommand builds monetr's whole command tree. Every call returns a new
// tree, so each one starts with its own flag values.
func NewRootCommand() *cobra.Command {
	rootCommand := &cobra.Command{
		Use:   "monetr",
		Short: "monetr's budgeting application",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	RegisterGlobalFlags(rootCommand)
	AdminCommand(rootCommand)
	DatabaseCommand(rootCommand)
	DevelopmentCommand(rootCommand)
	EncryptionCommand(rootCommand)
	JobCommand(rootCommand)
	ServeCommand(rootCommand)
	StatusCommand(rootCommand)
	VersionCommand(rootCommand)

	return rootCommand
}
