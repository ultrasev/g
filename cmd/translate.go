package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ultrasev/g/internal/translate"
)

func newTranslateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "translate <text>",
		Aliases: []string{"deepl"},
		Short:   "Translate text with DeepL (zh → en, others → zh)",
		Long: `Translate text with DeepL. Chinese input is translated to English,
anything else to Chinese.

Requires G_DEEPL_AUTH_KEY in ~/.config/g.env (see g.env.example).`,
		Example: `  g translate 你好世界          # → Hello, World
  g translate "Hello world"    # → 你好，世界`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := translate.Translate(args[0])
			if err != nil {
				return err
			}
			fmt.Println(out)
			return nil
		},
	}
	return cmd
}
