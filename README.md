# g — personal CLI toolkit

A single static Go binary with a handful of everyday commands: translate, shorten URLs,
push notifications, upload files, SCP to Jellyfin, Wubi lookup, file search, and more.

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
g -env                        # shows the path and which keys are set (never the values)
```

- Lookup order per key: process environment first, then the file. Point `$G_ENV` at a different file if you like.
- A command whose key is missing prints exactly which key to add — nothing fails obscurely.
- Copy `~/.config/g.env` to each new device (scp, chezmoi, age-encrypted, …). That is the whole setup.

## Commands

```bash
g -a                     # Random account names and passwords
g -audio <file>          # Audio metadata (needs ffprobe)
g -bitly <url>           # Shorten a URL                      G_BITLY_TOKEN
g -cc <MB>               # Create a junk cc.txt of N MB
g -ddys                  # List ddys video tasks               G_DDYS_TOKEN
g -deepl <text>          # Translate zh<->en via DeepL         G_DEEPL_AUTH_KEY
g -encode <string>       # Obfuscate a string
g -env                   # Config path + which keys are set
g -fd <pattern> [path]   # Find files by glob/substring
g -inform <message>      # Push a notification (-title/-url/-icon)   G_INFORM_ENDPOINT
g -jellyfin <file>       # SCP to the Jellyfin server          G_JELLYFIN_USER/HOST/DEST
g -r, -regex <keyword>   # Search file contents
g -u, -upload <file>     # Upload a file, get a share link    G_UPLOAD_ENDPOINT
g -wubi <pinyin>         # Wubi code lookup
g -version               # Print version
g <command> -h           # Detailed help
```

See [EXAMPLES.md](EXAMPLES.md) for sample output.

## Development

```bash
go build -ldflags="-s -w" g.go     # native
make build-linux                   # cross-compile for Linux (host arch)
go vet ./... && gofmt -l .
```

Releases are cut by [goreleaser](https://goreleaser.com) via GitHub Actions on every `v*` tag:

```bash
git tag v0.2.0 && git push origin v0.2.0
```

## License

Personal tool — use freely, no warranty.
