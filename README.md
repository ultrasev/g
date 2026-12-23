# g — personal CLI toolkit

A single static Go binary with a handful of everyday commands: translate, shorten URLs,
push notifications, upload files, SCP to Jellyfin, Wubi lookup, file search, and more.

Built with [cobra](https://github.com/spf13/cobra): POSIX flags, `--help` everywhere,
shell completions, typo suggestions, and proper exit codes.

**Nothing personal is compiled in.** Tokens and server addresses live in a local config
file that you copy to each device yourself.

## Install

```bash
go install github.com/ultrasev/g@latest
```

Or pick a prebuilt binary from [Releases](https://github.com/ultrasev/g/releases)
(`linux`/`darwin`, `amd64`/`arm64`, fully static):

```bash
curl -fsSL https://raw.githubusercontent.com/ultrasev/g/master/install.sh | bash
```

## Configure

```bash
mkdir -p ~/.config && chmod 700 ~/.config
curl -fsSL https://raw.githubusercontent.com/ultrasev/g/master/g.env.example > ~/.config/g.env
chmod 600 ~/.config/g.env
$EDITOR ~/.config/g.env      # fill in what you use
g env                         # shows the path and which keys are set (never the values)
```

- Lookup order per key: process environment first, then the file. Point `$G_ENV` at a different file if you like.
- A command whose key is missing prints exactly which key to add — nothing fails obscurely.
- Copy `~/.config/g.env` to each new device (scp, chezmoi, age-encrypted, …). That is the whole setup.

## Commands

```bash
g accounts                 # Random account names and passwords        (alias: acc)
g audio <file>             # Audio metadata (needs ffprobe)
g shorten <url>            # Shorten a URL via Bitly                   G_BITLY_TOKEN
g cc <MB>                  # Create a junk cc.txt of N MB
g encode <string>          # Obfuscate a string
g env                      # Config path + which keys are set
g find <pattern> [path]    # Find files by glob/substring              (alias: fd)
g grep <keyword>           # Search file contents (skips .git)         (alias: regex)
g notify <message>         # Push a notification                       G_INFORM_ENDPOINT
g push <file>              # scp to the Jellyfin server                G_JELLYFIN_*
g translate <text>         # DeepL zh<->en                             G_DEEPL_AUTH_KEY
g upload <file>            # Upload a file, get share links            G_UPLOAD_ENDPOINT
g wubi <pinyin>            # Wubi code lookup
g --version                # Print version (-v)
g completion [bash|zsh|fish|powershell]
```

Flags follow POSIX conventions (`--title`, `--url`, `--icon`); every command has
`--help`. See [EXAMPLES.md](EXAMPLES.md) for sample output.

### Migrating from flag-style commands

The old `-flag` style still works via a deprecation shim:

```bash
g -upload f.txt    # → notice: "-upload" is deprecated, use 'g upload' instead
```

Mapping: `-a`→`accounts`, `-bitly`→`shorten`, `-deepl`→`translate`, `-fd`→`find`,
`-inform`→`notify`, `-jellyfin`→`push`, `-regex`/`-r`→`grep`, `-upload`/`-u`→`upload`,
`-encode`, `-cc`, `-audio`, `-wubi`, `-env` (all unchanged names).

## Development

```
.
├── main.go            # entry point
├── cmd/               # cobra commands (CLI layer: parsing + output)
└── internal/          # feature logic (accounts, audio, bitly, config, files,
                       #   inform, jellyfin, obfuscate, translate, upload, wubi)
```

```bash
go build -ldflags="-s -w" .         # native
make build-all                      # cross-compile every release target
go vet ./... && gofmt -l .
```

Releases are cut by [goreleaser](https://goreleaser.com) via GitHub Actions on every `v*` tag:

```bash
git tag v0.2.0 && git push origin v0.2.0
```

## License

Personal tool — use freely, no warranty.
