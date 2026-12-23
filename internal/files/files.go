// Package files provides local file helpers: name search, content search
// and junk-file creation.
package files

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Find returns paths under root whose base name matches pattern. Patterns
// containing glob characters (*, ?, [) use filepath.Match; otherwise a
// case-insensitive substring match is performed.
func Find(pattern, root string) ([]string, error) {
	if root == "" {
		root = "."
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("path does not exist: %s", root)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", root)
	}

	hasGlob := strings.ContainsAny(pattern, "*?[")
	var matches []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		var matched bool
		if hasGlob {
			matched, _ = filepath.Match(pattern, d.Name())
		} else {
			matched = strings.Contains(strings.ToLower(d.Name()), strings.ToLower(pattern))
		}
		if matched {
			matches = append(matches, path)
		}
		return nil
	})
	return matches, err
}

// Grep runs `grep -r <keyword> --exclude-dir=.git` under the current
// directory and returns its combined output.
func Grep(keyword string) (string, error) {
	cmd := exec.Command("grep", "-r", keyword, "--exclude-dir=.git")
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if ok := asExitError(err, &exitErr); ok && exitErr.ExitCode() == 1 {
			return "", nil // grep: no matches
		}
		return "", err
	}
	return string(out), nil
}

func asExitError(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}

// JunkFile creates fileName filled with sizeMB of random bytes, reporting
// progress via the optional callback (done, total writes).
func JunkFile(fileName string, sizeMB int, progress func(done, total int)) error {
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	sizeBytes := sizeMB * (1 << 20)
	buffer := make([]byte, 1<<20)
	total := sizeBytes / len(buffer)
	for done := 0; done < total; done++ {
		_, _ = rand.Read(buffer)
		if _, err := file.Write(buffer); err != nil {
			return err
		}
		if progress != nil {
			progress(done+1, total)
		}
	}
	return nil
}
