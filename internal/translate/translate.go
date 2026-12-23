// Package translate provides DeepL translation. Chinese input is translated
// to English; anything else to Chinese.
package translate

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/ultrasev/g/internal/config"
)

const endpoint = "https://api-free.deepl.com/v2/translate"

type Lang string

const (
	En Lang = "EN"
	Zh Lang = "ZH"
)

// targetLang picks the output language by script: Chinese in → English out,
// anything else → Chinese out.
func targetLang(text string) Lang {
	for _, c := range text {
		if c >= '一' && c <= '龥' {
			return En
		}
	}
	return Zh
}

// Translate returns text translated via DeepL, using G_DEEPL_AUTH_KEY.
func Translate(text string) (string, error) {
	key, err := config.Need("G_DEEPL_AUTH_KEY")
	if err != nil {
		return "", err
	}

	params := url.Values{}
	params.Add("text", text)
	params.Add("target_lang", string(targetLang(text)))

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return "", err
	}
	// DeepL retired the auth_key form field; the key goes in a header now.
	req.Header.Set("Authorization", "DeepL-Auth-Key "+key)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Translations []struct {
			Text string `json:"text"`
		} `json:"translations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("deepl: HTTP %d", resp.StatusCode)
	}
	if len(result.Translations) == 0 {
		return "", fmt.Errorf("deepl returned no translation")
	}
	return result.Translations[0].Text, nil
}
