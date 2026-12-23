package apps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// JellyfinSCP copies a file to the Jellyfin media server using SCP.
// Target comes from G_JELLYFIN_USER / G_JELLYFIN_HOST / G_JELLYFIN_DEST.
func JellyfinSCP(filePath string) error {
	// Validate file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", filePath)
	}

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("error getting file info: %v", err)
	}

	user, err := Need("G_JELLYFIN_USER")
	if err != nil {
		return err
	}
	host, err := Need("G_JELLYFIN_HOST")
	if err != nil {
		return err
	}
	destPath, err := Need("G_JELLYFIN_DEST")
	if err != nil {
		return err
	}

	destination := fmt.Sprintf("%s@%s:%s", user, host, destPath)
	fileName := filepath.Base(filePath)

	fmt.Printf("Transferring: %s\n", fileName)
	fmt.Printf("        Size: %.2f MB\n", float64(fileInfo.Size())/1024/1024)
	fmt.Printf("          To: %s\n", destination)

	// Execute SCP command
	cmd := exec.Command("scp", filePath, destination)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin // Allow password input if needed

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("SCP transfer failed: %v", err)
	}

	fmt.Printf("[OK] Transfer complete: %s%s\n", destPath, fileName)

	return nil
}
