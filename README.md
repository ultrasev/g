# g — personal CLI toolkit

A single static Go binary with a handful of everyday commands: shorten URLs, upload
files, SCP to Jellyfin, Wubi lookup, random credentials, audio metadata.

Built with [cobra](https://github.com/spf13/cobra): POSIX flags, `--help` everywhere,
typo suggestions, and proper exit codes.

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
g accounts             # Random account names and passwords    (alias: acc)
g audio <file>         # Audio metadata (needs ffprobe)
g shorten <url>        # Shorten a URL via Bitly               G_BITLY_TOKEN  (alias: bitly)
g cc <MB>              # Create a junk cc.txt of N MB
g env                  # Config path + which keys are set
g push <file>          # scp to the Jellyfin server            G_JELLYFIN_*   (alias: jellyfin)
g upload <file>        # Upload a file, get share links        G_UPLOAD_ENDPOINT
g wubi <pinyin>        # Wubi code lookup
g --version            # Print version (-v)
```

Flags follow POSIX conventions; every command has `--help`.
See [EXAMPLES.md](EXAMPLES.md) for sample output.

## Development

```
.
├── main.go            # entry point
├── cmd/               # cobra commands (CLI layer: parsing + output)
└── internal/          # feature logic (accounts, audio, bitly, config, files,
                       #   jellyfin, upload, wubi)
```

```bash
go build -ldflags="-s -w" .         # native
make build-all                      # cross-compile every release target
go vet ./... && gofmt -l .
```

Releases are cut by [goreleaser](https://goreleaser.com) via GitHub Actions on every `v*` tag:

```bash
git tag v0.4.0 && git push origin v0.4.0
```

## License

Personal tool — use freely, no warranty.
