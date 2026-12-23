package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/config"
)

func newEnvCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "env",
		Short: "Show config file path and which settings are set (values are never printed)",
		Long: `Show the config file path and which settings are set.

Lookup order per key: process environment, then the config file
($G_ENV, default ~/.config/g.env). Template: g.env.example in the repo.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, exists, entries := config.Status()
			fmt.Println("config:", path)
			if !exists {
				fmt.Println("  (file not found — copy g.env.example there and fill it in)")
			}
			for _, e := range entries {
				mark, src := "✗", "unset"
				if e.Source != "" {
					mark, src = "✓", "set ("+e.Source+")"
				}
				fmt.Printf("  %-20s %s %s\n", e.Key, mark, src)
			}
			_ = os.Stdout
			return nil
		},
	}
	return cmd
}
