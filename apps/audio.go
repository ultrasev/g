package apps

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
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

func AudioMetadata(filePath string) {
	// Command to run ffprobe and get audio info
	cmd := exec.Command("ffprobe", "-print_format", "json", "-show_streams", "-select_streams", "a", filePath)

	// Run the command and collect its output
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Parse the JSON output
	var result map[string]interface{}
	if err := json.Unmarshal(out, &result); err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	// Extract audio stream information
	streams, ok := result["streams"].([]interface{})
	if !ok || len(streams) == 0 {
		fmt.Println("No audio streams found")
		return
	}
	audioStream := streams[0].(map[string]interface{})

	// Populate audio info struct
	audioInfo := AudioInfo{
		Format:        getStringValue(audioStream["format"]),
		Duration:      getRoundedDuration(audioStream["duration"]),
		BitRate:       getStringValue(audioStream["bit_rate"]),
		SampleRate:    getStringValue(audioStream["sample_rate"]),
		Channels:      getStringValue(audioStream["channels"]),
		CodecName:     getStringValue(audioStream["codec_name"]),
		CodecLong:     getStringValue(audioStream["codec_long"]),
		CodecType:     getStringValue(audioStream["codec_type"]),
		ChannelLayout: getStringValue(audioStream["channel_layout"]),
	}

	// Convert audio info struct to JSON
	audioJSON, err := json.MarshalIndent(audioInfo, "", "  ")
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return
	}

	// Print the JSON
	fmt.Println(string(audioJSON))
}

func getStringValue(value interface{}) string {
	if str, ok := value.(string); ok {
		return str
	}
	return ""
}

func getRoundedDuration(value interface{}) string {
	if str, ok := value.(string); ok {
		if duration, err := strconv.ParseFloat(str, 64); err == nil {
			return fmt.Sprintf("%.2f", duration)
		}
	}
	return ""
}
