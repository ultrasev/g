package apps

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// informPayload is the JSON body sent to the Inform API.
type informPayload struct {
	Title   string `json:"title,omitempty"`
	Message string `json:"message,omitempty"`
	Icon    string `json:"icon,omitempty"`
	URL     string `json:"url,omitempty"`
}

// Inform sends a push notification via the Inform API (a Bark proxy),
// endpoint taken from the G_INFORM_ENDPOINT setting.
// message is required; title, url and icon are optional.
func Inform(message, title, url, icon string) error {
	if message == "" {
		return fmt.Errorf("message is required")
	}
	endpoint, err := Need("G_INFORM_ENDPOINT")
	if err != nil {
		return err
	}

	body, _ := json.Marshal(informPayload{
		Title:   title,
		Message: message,
		Icon:    icon,
		URL:     url,
	})

	resp, err := http.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(respBody))
	}

	fmt.Println(SUCCESS_EMOJI, "notification sent")
	return nil
}
