// Package files provides local file helpers.
package files

import (
	"math/rand"
	"os"
)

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
