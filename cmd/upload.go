package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/upload"
)

func newUploadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <file>",
		Short: "Upload a file to your transfer service and print share links",
		Long: `Upload a file to your transfer service and print share links.

Requires G_UPLOAD_ENDPOINT in ~/.config/g.env (see g.env.example).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := upload.Upload(args[0])
			if err != nil {
				return err
			}
			fmt.Printf("[ok] upload complete\n     URL: %s\n  Direct: %s\n    Time: %v (%.2f MB/s)\n",
				res.URL, res.Direct, res.Duration.Round(1e6), res.SpeedMBs)
			return nil
		},
	}
	return cmd
}
