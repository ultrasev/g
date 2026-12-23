package apps

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const ERROR_EMOJI = "❌"
const SUCCESS_EMOJI = "✅"

type BitlyRequest struct {
	LongURL string `json:"long_url"`
}

type BitlyResponse struct {
	CreatedAt      string   `json:"created_at"`
	ID             string   `json:"id"`
	Link           string   `json:"link"`
	CustomBitlinks []string `json:"custom_bitlinks"`
	LongURL        string   `json:"long_url"`
	Archived       bool     `json:"archived"`
	Tags           []string `json:"tags"`
	Deeplinks      []any    `json:"deeplinks"`
	References     struct {
		Group string `json:"group"`
	} `json:"references"`
}

func preprocessLongUrl(longUrl string) string {
	if !strings.HasPrefix(longUrl, "http") {
		longUrl = "https://" + longUrl
	}
	return longUrl
}

// BitlyHelper shortens longUrl using the G_BITLY_TOKEN setting.
func BitlyHelper(longUrl string) (string, error) {
	accessToken, err := Need("G_BITLY_TOKEN")
	if err != nil {
		return "", err
	}
	longUrl = preprocessLongUrl(longUrl)
	endpoint := "https://api-ssl.bitly.com/v4/shorten"
	reqBody := BitlyRequest{LongURL: longUrl}
	jsonReqBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	// Create a new request using http
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonReqBody))
	if err != nil {
		return "", err
	}

	// Add headers to the request
	req.Header.Add("Authorization", "Bearer "+accessToken)
	req.Header.Add("Content-Type", "application/json")

	// Create a Client and send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("API请求错误：%s", string(body))
	}

	// Unmarshal the response body into the BitlyResponse struct
	var bitlyResp BitlyResponse
	err = json.Unmarshal(body, &bitlyResp)
	if err != nil {
		return "", err
	}

	// Return the full pretty-printed JSON response
	prettyBody, err := json.MarshalIndent(bitlyResp, "", "  ")
	if err != nil {
		return bitlyResp.Link, nil
	}
	return string(prettyBody), nil
}
