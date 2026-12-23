package apps

import (
	"fmt"
	"os/exec"
)

func RegexFile(keywords string) {
	// find files with content matching the given keywords, ignore .git directory
	fmt.Println("Searching for files with content matching the given keywords", keywords)
	grepArgs := append([]string{"-r"}, keywords)
	grepArgs = append(grepArgs, "--exclude-dir=.git")

	cmd := exec.Command("grep", grepArgs...)
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(out))
}
