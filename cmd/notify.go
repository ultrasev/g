package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/inform"
)

func newNotifyCmd() *cobra.Command {
	var title, url, icon string

	cmd := &cobra.Command{
		Use:     "notify <message>",
		Aliases: []string{"inform"},
		Short:   "Push a notification to your device",
		Long: `Push a notification to your device via the Inform API (Bark proxy).

Requires G_INFORM_ENDPOINT in ~/.config/g.env (see g.env.example).`,
		Example: `  g notify "deploy done"
  g notify --title "CI" --url "https://example.com/build/42" "deploy done"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := inform.Send(args[0], title, url, icon); err != nil {
				return err
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "sent")
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "short title shown at the top")
	cmd.Flags().StringVar(&url, "url", "", "URL opened when the notification is tapped")
	cmd.Flags().StringVar(&icon, "icon", "", "icon URL displayed alongside")
	return cmd
}
