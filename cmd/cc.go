package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/files"
)

func newCCCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cc <MB>",
		Short: "Create a junk file cc.txt of N MB (random bytes)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, err := strconv.Atoi(args[0])
			if err != nil || n < 0 {
				return fmt.Errorf("invalid size %q: want a non-negative integer", args[0])
			}
			return files.JunkFile("cc.txt", n, func(done, total int) {
				percent := float64(done) / float64(total) * 100
				hashes := int(percent) / 2
				fmt.Fprintf(os.Stderr, "\r[%s%s] %.2f%%",
					strings.Repeat("∼", hashes), strings.Repeat(" ", 50-hashes), percent)
				if done == total {
					fmt.Fprintln(os.Stderr)
				}
			})
		},
	}
	return cmd
}
