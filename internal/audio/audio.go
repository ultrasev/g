// Package audio reads audio metadata via ffprobe.
package audio

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

type Info struct {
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

// Metadata runs ffprobe on filePath and returns the first audio stream's
// tags. A missing ffprobe yields an actionable error.
func Metadata(filePath string) (*Info, error) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return nil, fmt.Errorf("ffprobe not found — install ffmpeg (brew install ffmpeg / apt install ffmpeg)")
	}

	cmd := exec.Command("ffprobe", "-print_format", "json", "-show_streams", "-select_streams", "a", filePath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var result struct {
		Streams []map[string]any `json:"streams"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("parsing ffprobe output: %w", err)
	}
	if len(result.Streams) == 0 {
		return nil, fmt.Errorf("no audio streams found in %s", filePath)
	}
	s := result.Streams[0]

	return &Info{
		Format:        str(s["format_name"]),
		Duration:      rounded(s["duration"]),
		BitRate:       str(s["bit_rate"]),
		SampleRate:    str(s["sample_rate"]),
		Channels:      str(s["channels"]),
		CodecName:     str(s["codec_name"]),
		CodecLong:     str(s["codec_long"]),
		CodecType:     str(s["codec_type"]),
		ChannelLayout: str(s["channel_layout"]),
	}, nil
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func rounded(v any) string {
	if s, ok := v.(string); ok {
		if d, err := strconv.ParseFloat(s, 64); err == nil {
			return fmt.Sprintf("%.2f", d)
		}
	}
	return ""
}
