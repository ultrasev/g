// Package inform sends push notifications via the user's Inform endpoint
// (a Bark proxy), taken from G_INFORM_ENDPOINT.
package inform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ultrasev/g/internal/config"
)

// Payload is the JSON body sent to the Inform API.
type Payload struct {
	Title   string `json:"title,omitempty"`
	Message string `json:"message,omitempty"`
	Icon    string `json:"icon,omitempty"`
	URL     string `json:"url,omitempty"`
}

// Send pushes a notification. Message is required; title, url and icon are
// optional.
func Send(message, title, url, icon string) error {
	if message == "" {
		return fmt.Errorf("message is required")
	}
	endpoint, err := config.Need("G_INFORM_ENDPOINT")
	if err != nil {
		return err
	}

	body, _ := json.Marshal(Payload{Title: title, Message: message, Icon: icon, URL: url})
	resp, err := http.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		return fmt.Errorf("server returned HTTP %d: %s", resp.StatusCode, buf.String())
	}
	return nil
}
