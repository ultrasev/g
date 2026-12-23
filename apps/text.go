package apps

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	DEEPL_ENDPOINT      = "https://api-free.deepl.com/v2/translate"
	LangEN         Lang = "EN"
	LangZH         Lang = "ZH"
)

type Lang string

// targetLang picks the output language by script: Chinese in → English out,
// anything else → Chinese out.
func targetLang(text string) Lang {
	for _, c := range text {
		if c >= '一' && c <= '龥' {
			return LangEN
		}
	}
	return LangZH
}

type Translation struct {
	Translations []struct {
		Text string `json:"text"`
	} `json:"translations"`
}

// Deepl translates text via the DeepL API using the G_DEEPL_AUTH_KEY setting.
func Deepl(text string) (string, error) {
	key, err := Need("G_DEEPL_AUTH_KEY")
	if err != nil {
		return "", err
	}

	params := url.Values{}
	params.Add("text", text)
	params.Add("target_lang", string(targetLang(text)))

	// DeepL retired the auth_key form field; the key goes in a header now.
	req, err := http.NewRequest("POST", DEEPL_ENDPOINT, strings.NewReader(params.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "DeepL-Auth-Key "+key)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("deepl: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result Translation
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}
	if len(result.Translations) == 0 {
		return "", fmt.Errorf("deepl returned no translation")
	}
	return result.Translations[0].Text, nil
}
