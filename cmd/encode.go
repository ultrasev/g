package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/obfuscate"
)

func newEncodeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "encode <string>",
		Short: "Obfuscate a string (reversible cipher)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(obfuscate.Encode(args[0]))
			return nil
		},
	}
	return cmd
}
