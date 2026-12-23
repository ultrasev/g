// Package cmd wires up g's command-line interface.
package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// version is injected at build time via -ldflags "-X ...cmd.version=...".
var version = "dev"

func init() {
	// render a command's old flag aliases as "(-u, -upload)" in the usage
	// template, derived from the legacy shim map
	cobra.AddTemplateFunc("legacyFlags", func(cmd string) string {
		var flags []string
		for flag, mapped := range legacy {
			if mapped == cmd && !strings.HasPrefix(flag, "--") {
				flags = append(flags, flag)
			}
		}
		if len(flags) == 0 {
			return ""
		}
		sort.Strings(flags)
		return "(" + strings.Join(flags, ", ") + ")"
	})
}

// legacy maps the old flag-style invocations (g -upload x) to subcommands
// (g upload x) so existing muscle memory and scripts keep working.
var legacy = map[string]string{
	"-a": "accounts", "--a": "accounts",
	"-audio": "audio", "--audio": "audio",
	"-bitly": "shorten", "--bitly": "shorten",
	"-cc": "cc", "--cc": "cc",
	"-encode": "encode", "--encode": "encode",
	"-env": "env", "--env": "env",
	"-fd": "find", "--fd": "find",
	"-inform": "notify", "--inform": "notify",
	"-jellyfin": "push", "--jellyfin": "push",
	"-r": "grep", "--r": "grep", "-regex": "grep", "--regex": "grep",
	"-u": "upload", "--u": "upload", "-upload": "upload", "--upload": "upload",
	"-wubi": "wubi", "--wubi": "wubi",
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "g <command> [args]",
		Short: "g — a personal CLI toolkit",
		Long: `g — a personal CLI toolkit.

Run 'g <command> --help' for details on any command.

Settings (tokens, endpoints, server addresses) are never built in:
they are read from the environment, then ~/.config/g.env
(template: g.env.example). Run 'g env' to inspect.`,
		SilenceUsage:  true, // don't dump help on runtime errors
		SilenceErrors: true, // Execute handles printing + exit codes
	}

	// list aliases inline in the root help, e.g. "shorten (bitly)  Shorten a URL"
	root.SetUsageTemplate(usageTemplate)

	// --version/-v (defined manually so we control the shorthand)
	root.Flags().BoolP("version", "v", false, "print version")
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if v, _ := cmd.Flags().GetBool("version"); v {
			fmt.Println("g " + version)
			return nil
		}
		return cmd.Help()
	}
	return root
}

// usageTemplate is cobra's default usage template with one change: the
// Available Commands list renders each command's aliases inline.
const usageTemplate = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{rpad (legacyFlags .Name) 14}} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{rpad (legacyFlags .Name) 14}} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{rpad (legacyFlags .Name) 14}} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

// Execute runs the root command with legacy-argument shimming and process
// exit-code handling. It never returns normally on error.
func Execute() {
	if len(os.Args) > 1 {
		if mapped, ok := legacy[os.Args[1]]; ok {
			fmt.Fprintf(os.Stderr, "note: %q is deprecated, use 'g %s' instead\n", os.Args[1], mapped)
			os.Args[1] = mapped
		}
	}

	root := newRootCmd()
	root.AddCommand(
		newAccountsCmd(),
		newAudioCmd(),
		newShortenCmd(),
		newCCCmd(),
		newEncodeCmd(),
		newEnvCmd(),
		newFindCmd(),
		newGrepCmd(),
		newNotifyCmd(),
		newPushCmd(),
		newTranslateCmd(),
		newUploadCmd(),
		newWubiCmd(),
	)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "g:", err)
		os.Exit(1)
	}
}
