package apps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ConfigKeys are the settings g reads at runtime, in the order `g -env` shows
// them. A value is looked up in the process environment first, then in the
// config file. Nothing is ever compiled into the binary.
var ConfigKeys = []string{
	"G_BITLY_TOKEN",
	"G_DEEPL_AUTH_KEY",
	"G_DDYS_TOKEN",
	"G_DDYS_ENDPOINT",
	"G_INFORM_ENDPOINT",
	"G_JELLYFIN_USER",
	"G_JELLYFIN_HOST",
	"G_JELLYFIN_DEST",
	"G_UPLOAD_ENDPOINT",
}

// EnvPath is the config file: $G_ENV when set, otherwise ~/.config/g.env.
func EnvPath() string {
	if p := os.Getenv("G_ENV"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "g.env")
}

var (
	loadOnce sync.Once
	fileEnv  map[string]string
)

// parseEnv parses KEY=VALUE lines. Blank lines and # comments are skipped;
// an optional "export " prefix and surrounding quotes are removed.
func parseEnv(data string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		m[k] = v
	}
	return m
}

// loadFile reads the config file once per process. A missing or unreadable
// file is not an error: lookups simply report every key as unset.
func loadFile() {
	loadOnce.Do(func() {
		fileEnv = map[string]string{}
		p := EnvPath()
		if p == "" {
			return
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return
		}
		fileEnv = parseEnv(string(data))
	})
}

// Lookup returns the value for key and where it came from: "env", "file",
// or "" when it is not set anywhere.
func Lookup(key string) (value, source string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v, "env"
	}
	loadFile()
	if v, ok := fileEnv[key]; ok && v != "" {
		return v, "file"
	}
	return "", ""
}

// Secret returns the setting key from the environment or the config file,
// or "" when unset. File values are kept in-process and never exported to
// child processes.
func Secret(key string) string {
	v, _ := Lookup(key)
	return v
}

// Need is Secret for required settings: when the key is unset it returns an
// actionable error instead of letting the downstream API call fail obscurely.
func Need(key string) (string, error) {
	v, src := Lookup(key)
	if src == "" {
		return "", fmt.Errorf("%s is not set — add it to %s (template: g.env.example) or export it", key, EnvPath())
	}
	return v, nil
}

// EnvEntry is one row of `g -env` output.
type EnvEntry struct {
	Key    string
	Source string // "env", "file" or "" (unset)
}

// EnvStatus reports the config path, whether that file exists, and the
// source of every ConfigKeys entry. Values are intentionally not returned.
func EnvStatus() (path string, fileExists bool, entries []EnvEntry) {
	path = EnvPath()
	_, err := os.Stat(path)
	fileExists = err == nil
	for _, k := range ConfigKeys {
		_, src := Lookup(k)
		entries = append(entries, EnvEntry{Key: k, Source: src})
	}
	return path, fileExists, entries
}
