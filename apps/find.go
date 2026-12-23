package apps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FindFiles recursively searches under root for files whose names match pattern.
// Patterns containing glob characters (*, ?, [) use filepath.Match; otherwise a
// case-insensitive substring match is performed.
func FindFiles(pattern, root string) {
	if root == "" {
		root = "."
	}

	info, err := os.Stat(root)
	if err != nil {
		fmt.Println(ERROR_EMOJI, "path does not exist:", root)
		return
	}
	if !info.IsDir() {
		fmt.Println(ERROR_EMOJI, "not a directory:", root)
		return
	}

	hasGlob := strings.ContainsAny(pattern, "*?[")

	count := 0
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		var matched bool
		if hasGlob {
			matched, _ = filepath.Match(pattern, d.Name())
		} else {
			matched = strings.Contains(strings.ToLower(d.Name()), strings.ToLower(pattern))
		}
		if matched {
			fmt.Println(path)
			count++
		}
		return nil
	})

	if count == 0 {
		fmt.Println("No matches found for:", pattern)
	}
}
