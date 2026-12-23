package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/accounts"
)

func newAccountsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "accounts",
		Aliases: []string{"acc"},
		Short:   "Generate random account names and passwords",
		Long: `Generate random credentials: alphanumeric ids, hex strings and
passwords guaranteeing upper + lower + digits + @*#.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(accounts.Report())
			return nil
		},
	}
	return cmd
}
