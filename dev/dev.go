package dev

import (
	// "flag"
	"github.com/ultrasev/g/apps"

	// "github.com/joho/godotenv"
	// "gitlab.com/slippery/gofast/io"

	"fmt"
	"os/exec"
)

type AudioInfo struct {
	Format        string `json:"format"`
	Duration      string `json:"duration"`
	BitRate       string `json:"bit_rate"`
	SampleRate    string `json:"sample_rate"`
	Channels      string `json:"channels"`
	CodecName     string `json:"codec_name"`
	CodecLong     string `json:"codec_long"`
	CodecType     string `json:"codec_type"`
	ChannelLayout string `json:"channel_layout"`
}

func findFile(keywords string) {
	// find files with the given keywords, ignore .git directory
	cmd := exec.Command("find", ".", "-type", "f", "-not", "-path", "*/.git/*", "-name", "*"+keywords+"*")
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(out))
}

func main() {
	out, err := apps.Deepl("Hello, World!")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(out)
}
