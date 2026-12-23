// Package bitly shortens URLs via the Bitly API.
package bitly

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ultrasev/g/internal/config"
)

const endpoint = "https://api-ssl.bitly.com/v4/shorten"

// Shorten returns a short link for longURL, using G_BITLY_TOKEN.
func Shorten(longURL string) (string, error) {
	token, err := config.Need("G_BITLY_TOKEN")
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(longURL, "http") {
		longURL = "https://" + longURL
	}

	body, _ := json.Marshal(map[string]string{"long_url": longURL})
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Link    string `json:"link"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("bitly: HTTP %d: %s", resp.StatusCode, result.Message)
	}
	if result.Link == "" {
		return "", fmt.Errorf("bitly returned no link")
	}
	return result.Link, nil
}
