package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/bitly"
)

func newShortenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "shorten <url>",
		Aliases: []string{"bitly"},
		Short:   "Shorten a URL via Bitly",
		Long: `Shorten a URL via Bitly.

Requires G_BITLY_TOKEN in ~/.config/g.env (see g.env.example).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			link, err := bitly.Shorten(args[0])
			if err != nil {
				return err
			}
			fmt.Println(link)
			return nil
		},
	}
	return cmd
}
