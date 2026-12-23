package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/wubi"
)

func newWubiCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wubi <pinyin>",
		Short: "Look up Wubi input codes by pinyin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := wubi.Lookup(args[0])
			if err != nil {
				return err
			}
			fmt.Printf("  %-4s  %-10s  %s\n", "char", "wubi", "pinyin")
			fmt.Println(strings.Repeat("─", 40))
			for _, r := range rows {
				fmt.Printf("  %-4s  %-10s  %s\n", r.Char, r.Code, r.Pinyin)
			}
			fmt.Println(strings.Repeat("─", 40))
			fmt.Println(" " + wubi.SourceURL(args[0]))
			return nil
		},
	}
	return cmd
}
