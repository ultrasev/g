// Package jellyfin copies files to the user's Jellyfin media server via
// scp, targeting user@host:dest from G_JELLYFIN_USER / G_JELLYFIN_HOST /
// G_JELLYFIN_DEST.
package jellyfin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ultrasev/g/internal/config"
)

// Destination renders the configured scp target as user@host:dest.
func Destination() (string, error) {
	user, err := config.Need("G_JELLYFIN_USER")
	if err != nil {
		return "", err
	}
	host, err := config.Need("G_JELLYFIN_HOST")
	if err != nil {
		return "", err
	}
	dest, err := config.Need("G_JELLYFIN_DEST")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s@%s:%s", user, host, dest), nil
}

// SCP streams scp for filePath to the configured destination, wiring the
// child process's stdio through so password prompts work.
func SCP(filePath string) error {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", filePath)
	}

	dest, err := Destination()
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Transferring: %s\n", filepath.Base(filePath))
	fmt.Fprintf(os.Stderr, "        To: %s\n", dest)

	cmd := exec.Command("scp", filePath, dest)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin // allow password input when no ssh key is set up
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("scp failed: %w", err)
	}

	fmt.Fprintf(os.Stderr, "[ok] transfer complete\n")
	return nil
}
