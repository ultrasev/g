package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/files"
)

func newGrepCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "grep <keyword>",
		Aliases: []string{"regex"},
		Short:   "Search file contents for a keyword (recursive, skips .git)",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := files.Grep(args[0])
			if err != nil {
				return err
			}
			if strings.TrimSpace(out) == "" {
				return fmt.Errorf("no matches found for %q", args[0])
			}
			fmt.Print(out)
			return nil
		},
	}
	return cmd
}
