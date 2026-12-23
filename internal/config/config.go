// Package config resolves g's runtime settings from the process environment
// and, as a fallback, from a local env file (~/.config/g.env or $G_ENV).
// Values are read lazily at call time; nothing is compiled into the binary.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Keys are the settings g reads, in the order `g env` lists them.
var Keys = []string{
	"G_BITLY_TOKEN",
	"G_DEEPL_AUTH_KEY",
	"G_INFORM_ENDPOINT",
	"G_JELLYFIN_USER",
	"G_JELLYFIN_HOST",
	"G_JELLYFIN_DEST",
	"G_UPLOAD_ENDPOINT",
}

// Path is the config file: $G_ENV when set, otherwise ~/.config/g.env.
func Path() string {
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
	once  sync.Once
	cache map[string]string
)

// parseEnv parses KEY=VALUE lines. Blank lines and # comments are skipped;
// an optional "export " prefix and matching surrounding quotes are removed.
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

func loadFile() {
	once.Do(func() {
		cache = map[string]string{}
		p := Path()
		if p == "" {
			return
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return
		}
		cache = parseEnv(string(data))
	})
}

// Source names where a setting was found.
const (
	SourceEnv   = "env"
	SourceFile  = "file"
	SourceUnset = ""
)

// Lookup returns the value for key and where it came from: "env", "file",
// or "" when it is not set anywhere.
func Lookup(key string) (value, source string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v, SourceEnv
	}
	loadFile()
	if v, ok := cache[key]; ok && v != "" {
		return v, SourceFile
	}
	return "", SourceUnset
}

// Get returns the setting for key, or "" when unset. File values stay
// in-process and are never exported to child processes.
func Get(key string) string {
	v, _ := Lookup(key)
	return v
}

// Need is Get for required settings: when the key is unset it returns an
// actionable error instead of letting the downstream API call fail obscurely.
func Need(key string) (string, error) {
	v, src := Lookup(key)
	if src == SourceUnset {
		return "", fmt.Errorf("%s is not set — add it to %s (template: g.env.example) or export it", key, Path())
	}
	return v, nil
}

// Entry is one row of `g env` output.
type Entry struct {
	Key    string
	Source string // "env", "file" or "" (unset)
}

// Status reports the config path, whether that file exists, and the source
// of every Keys entry. Values are intentionally not returned.
func Status() (path string, fileExists bool, entries []Entry) {
	path = Path()
	_, err := os.Stat(path)
	fileExists = err == nil
	for _, k := range Keys {
		_, src := Lookup(k)
		entries = append(entries, Entry{Key: k, Source: src})
	}
	return path, fileExists, entries
}
