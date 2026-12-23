package cmd

import (
	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/jellyfin"
)

func newPushCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "push <file>",
		Aliases: []string{"jellyfin"},
		Short:   "Copy a file to the Jellyfin media server via scp",
		Long: `Copy a file to the Jellyfin media server via scp.

Destination is built from settings in ~/.config/g.env (see
g.env.example): $G_JELLYFIN_USER@$G_JELLYFIN_HOST:$G_JELLYFIN_DEST.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return jellyfin.SCP(args[0])
		},
	}
	return cmd
}
