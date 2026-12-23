package apps

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func printProgressBar(iteration, total int) {
	percent := float64(iteration) / float64(total) * 100
	hashes := int(percent) / 2 // Each hash represents 2%
	spaces := 50 - hashes
	bar := "\r[" + strings.Repeat("∼", hashes) + strings.Repeat(" ", spaces) + "] "
	fmt.Printf("%s%.2f%%", bar, percent)
	if iteration == total {
		fmt.Println() // Print a newline once we are done
	}
}

func RandomFile(fileName string, sizeInMB int) error {
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	sizeInBytes := sizeInMB * (1 << 20)
	bufferSize := 1 << 20 // 1MB buffer
	buffer := make([]byte, bufferSize)

	totalWrites := sizeInBytes / bufferSize
	for written := 0; written < totalWrites; written++ {
		rand.Read(buffer)
		_, err := file.Write(buffer)
		if err != nil {
			return err
		}

		printProgressBar(written+1, totalWrites)
	}

	return nil
}

// func main() {
// 	if err := createFileOfSizeWithProgress("cc.txt", 112); err != nil {
// 		fmt.Printf("Failed to create file: %v\n", err)
// 	}
// }
