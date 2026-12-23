package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/files"
)

func newFindCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "find <pattern> [path]",
		Aliases: []string{"fd"},
		Short:   "Find files by glob or substring",
		Long: `Find files under [path] (default: current directory) whose names
match <pattern>. Patterns containing glob characters (*, ?, [) are
matched with filepath.Match; otherwise a case-insensitive substring
match is used.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := ""
			if len(args) == 2 {
				path = args[1]
			}
			matches, err := files.Find(args[0], path)
			if err != nil {
				return err
			}
			if len(matches) == 0 {
				return fmt.Errorf("no matches found for %q", args[0])
			}
			for _, m := range matches {
				fmt.Println(m)
			}
			return nil
		},
	}
	return cmd
}
