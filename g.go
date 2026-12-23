package main

import (
	"flag"
	"fmt"
	"github.com/ultrasev/g/apps"
	"os"
	"strconv"

	"gitlab.com/slippery/gofast/io"
)

// version is injected at build time via -ldflags "-X main.version=..." (goreleaser).
var version = "dev"

func main() {
	if len(os.Args) > 1 {
		cmd, rest := os.Args[1], os.Args[2:]
		switch cmd {
		case "-h", "--h", "-help", "--help":
			printMainUsage()
		case "-version", "--version":
			fmt.Println("g", version)
		case "-a", "--a":
			runAccounts(rest)
		case "-audio", "--audio":
			runAudio(rest)
		case "-bitly", "--bitly":
			runBitly(rest)
		case "-cc", "--cc":
			runCc(rest)
		case "-ddys", "--ddys":
			runDdys(rest)
		case "-deepl", "--deepl":
			runDeepl(rest)
		case "-encode", "--encode":
			runEncode(rest)
		case "-env", "--env":
			runEnv(rest)
		case "-fd", "--fd":
			runFd(rest)
		case "-inform", "--inform":
			runInform(rest)
		case "-jellyfin", "--jellyfin":
			runJellyfin(rest)
		case "-regex", "--regex", "-r", "--r":
			runRegex(rest)
		case "-upload", "--upload", "-u", "--u":
			runUpload(rest)
		case "-wubi", "--wubi":
			runWubi(rest)
		default:
			fmt.Println(apps.ERROR_EMOJI, "unknown command:", cmd)
			fmt.Println()
			printMainUsage()
		}
		return
	}
	printMainUsage()
}

// newFS creates a subcommand flagset whose -h/-help prints the given help text.
func newFS(name, help string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	fs.Usage = func() { fmt.Print(help) }
	return fs
}

func runAccounts(args []string) {
	fs := newFS("a", accountsHelp)
	fs.Parse(args)
	apps.GenerateAccounts()
}

func runAudio(args []string) {
	fs := newFS("audio", audioHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	io.Logger.Info("Parsing audio file: ", fs.Arg(0))
	apps.AudioMetadata(fs.Arg(0))
}

func runBitly(args []string) {
	fs := newFS("bitly", bitlyHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	u := fs.Arg(0)
	io.Logger.Info("Creating short url for: ", u)
	short, err := apps.BitlyHelper(u)
	if err != nil {
		fmt.Println(apps.ERROR_EMOJI, "failed to shorten URL:", err)
		return
	}
	fmt.Println(apps.SUCCESS_EMOJI, "shortened URL:")
	fmt.Println(short)
}

func runCc(args []string) {
	fs := newFS("cc", ccHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	n, err := strconv.Atoi(fs.Arg(0))
	if err != nil || n < 0 {
		fmt.Println(apps.ERROR_EMOJI, "invalid file size:", fs.Arg(0))
		return
	}
	if err := apps.RandomFile("cc.txt", n); err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
	}
}

func runEncode(args []string) {
	fs := newFS("encode", encodeHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	fmt.Println("Encoded string:", apps.EncodeString(fs.Arg(0)))
}

func runDdys(args []string) {
	fs := newFS("ddys", ddysHelp)
	fs.Parse(args)
	if err := apps.Ddys(); err != nil {
		fmt.Println(apps.ERROR_EMOJI, err)
	}
}

func runDeepl(args []string) {
	fs := newFS("deepl", deeplHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	out, err := apps.Deepl(fs.Arg(0))
	if err != nil {
		fmt.Println(apps.ERROR_EMOJI, err)
		return
	}
	fmt.Println(out)
}

func runEnv(args []string) {
	fs := newFS("env", envHelp)
	fs.Parse(args)
	path, exists, entries := apps.EnvStatus()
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
}

func runFd(args []string) {
	fs := newFS("fd", fdHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	apps.FindFiles(fs.Arg(0), fs.Arg(1))
}

func runJellyfin(args []string) {
	fs := newFS("jellyfin", jellyfinHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	io.Logger.Info("Transferring file to Jellyfin server: ", fs.Arg(0))
	if err := apps.JellyfinSCP(fs.Arg(0)); err != nil {
		fmt.Println(apps.ERROR_EMOJI, "failed to transfer file:", err)
	}
}

func runRegex(args []string) {
	fs := newFS("regex", regexHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	apps.RegexFile(fs.Arg(0))
}

func runUpload(args []string) {
	fs := newFS("upload", uploadHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	io.Logger.Info("Uploading file to temporary file transfer service: ", fs.Arg(0))
	if err := apps.Upload(fs.Arg(0)); err != nil {
		fmt.Println(apps.ERROR_EMOJI, "failed to upload file:", err)
	}
}

func runWubi(args []string) {
	fs := newFS("wubi", wubiHelp)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		return
	}
	if err := apps.WubiLookup(fs.Arg(0)); err != nil {
		fmt.Println(apps.ERROR_EMOJI, err)
	}
}

// runInform handles the `g -inform` subcommand with its own flags.
func runInform(args []string) {
	fs := flag.NewFlagSet("inform", flag.ExitOnError)
	fs.Usage = printInformHelp
	title := fs.String("title", "", "Short title shown at the top (optional)")
	url := fs.String("url", "", "URL opened when the notification is tapped (optional)")
	icon := fs.String("icon", "", "Icon URL displayed alongside the notification (optional)")
	message := fs.String("message", "", "Notification body text (required)")
	fs.Parse(args)

	msg := *message
	if msg == "" && fs.NArg() > 0 {
		msg = fs.Arg(0)
	}
	if msg == "" {
		printInformHelp()
		return
	}
	if err := apps.Inform(msg, *title, *url, *icon); err != nil {
		fmt.Println(apps.ERROR_EMOJI, "failed to send notification:", err)
	}
}

func printMainUsage() {
	fmt.Printf(`g - a personal CLI toolkit.

Usage:
  g <command> [args]
  g <command> -h    # show detailed help for a command

Commands:
  -a                    Generate random accounts and passwords
  -audio <file>         Print audio metadata
  -bitly <url>          Shorten a URL
  -cc <MB>              Create a junk file of N MB
  -ddys                  List ddys video tasks
  -deepl <text>          Translate (zh<->en) via DeepL
  -encode <string>      Encode a string
  -env                   Show config file path and which keys are set
  -fd <pattern> [path]  Find files by glob/substring (default path: .)
  -inform <message>     Push a notification to your device (supports -title/-url/-icon)
  -jellyfin <file>      SCP file to Jellyfin server
  -r, -regex <keyword>  Search file contents for keyword
  -u, -upload <file>    Upload a file and get a share link
  -version              Print version
  -wubi <pinyin>        Lookup Wubi code by pinyin

Run ` + "`g <command> -h`" + ` for examples and details on any command.

Settings (tokens, endpoints, server addresses) are never built in:
read ~/.config/g.env, see ` + "`g -env`" + `.
`)
}

const accountsHelp = `Accounts - generate random account names and passwords.

Usage:
  g -a

No arguments. Generated credentials are printed to stdout.
`

const audioHelp = `Audio - print metadata tags from an audio file (mp3, flac, m4a, ...).

Usage:
  g -audio <file>

Example:
  g -audio song.mp3
`

const bitlyHelp = `Bitly - shorten a URL via Bitly.

Usage:
  g -bitly <url>

Requires G_BITLY_TOKEN in ~/.config/g.env (see g.env.example).

Example:
  g -bitly https://example.com/very/long/path
`

const ddysHelp = `Ddys - list recent ddys video tasks.

Usage:
  g -ddys

Requires G_DDYS_ENDPOINT and G_DDYS_TOKEN in ~/.config/g.env (see g.env.example).
`

const deeplHelp = `Deepl - translate text with DeepL (Chinese in → English out, otherwise → Chinese).

Usage:
  g -deepl <text>

Requires G_DEEPL_AUTH_KEY in ~/.config/g.env (see g.env.example).

Example:
  g -deepl 你好世界
`

const envHelp = `Env - show the config file path and which settings are set (values are never printed).

Usage:
  g -env

Lookup order per key: process environment, then the config file
($G_ENV, default ~/.config/g.env). Template: g.env.example in the repo.
`

const ccHelp = `Cc - create a junk file named cc.txt of the given size.

Usage:
  g -cc <MB>

The size is in megabytes (must be a non-negative integer).

Example:
  g -cc 100        # creates cc.txt at ~100 MB
`

const encodeHelp = `Encode - encode a string (basic obfuscation).

Usage:
  g -encode <string>

Example:
  g -encode hello
`

const fdHelp = `Fd - recursively find files whose names match a pattern.

Usage:
  g -fd <pattern> [path]

Arguments:
  pattern   glob (e.g. *.yaml) or a substring.
            Glob matching is used when the pattern contains *, ?, or [;
            otherwise a case-insensitive substring match is used.
  path      directory to search (default: current directory).

Examples:
  g -fd '*.yaml' /tmp
  g -fd config .
  g -fd '*.go' ./apps
`

const jellyfinHelp = `Jellyfin - copy a file to the Jellyfin media server via SCP.

Usage:
  g -jellyfin <file>

Destination is built from settings in ~/.config/g.env (see g.env.example):
  G_JELLYFIN_USER@G_JELLYFIN_HOST:G_JELLYFIN_DEST

Example:
  g -jellyfin movie.mp4
`

const regexHelp = `Regex - search file contents (under the current directory) for a keyword.

Usage:
  g -regex <keyword>
  g -r <keyword>          (alias)

Example:
  g -r TODO
`

const uploadHelp = `Upload - upload a file to your transfer service and print a share link.

Usage:
  g -upload <file>
  g -u <file>             (alias)

Requires G_UPLOAD_ENDPOINT in ~/.config/g.env (see g.env.example).

Example:
  g -u file.zip
`

const wubiHelp = `Wubi - look up Wubi input codes by pinyin.

Usage:
  g -wubi <pinyin>

Example:
  g -wubi wo
`

func printInformHelp() {
	fmt.Print(`Inform - send a push notification to your device via the Inform API (Bark proxy).

Usage:
  g -inform <message>
  g -inform [flags] <message>
  g -inform -message <message> [flags]

Flags:
  -message <text>   Notification body text (required)
  -title <text>     Short title shown at the top (optional)
  -url <url>        URL opened when the notification is tapped (optional)
  -icon <url>       Icon URL displayed alongside the notification (optional)
  -h, -help         Show this help

Examples:
  # Simplest form: positional message
  g -inform 'build done'

  # With a title
  g -inform -title 'CI' 'deploy finished'

  # With a clickable link
  g -inform -title 'Build' -url https://example.com/build/123 'deployment finished'

  # With a custom icon
  g -inform -icon https://example.com/icon.png 'hello'

  # Equivalent using -message flag
  g -inform -message 'build done' -title 'CI'
`)
}
