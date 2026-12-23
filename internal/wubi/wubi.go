// Package wubi looks up Wubi input codes by pinyin on wubi.xuelai.com.
package wubi

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// Row is one character lookup result.
type Row struct {
	Char   string
	Code   string
	Pinyin string
}

var rowRe = regexp.MustCompile(`<a[^>]*title="([^"]+)">\s*(\S+)\s*</a>[\s\S]*?<span class="text-gray-900">\s*([\s\S]*?)</span>[\s\S]*?<span class="text-blue-600[^"]*">\s*(\S+)\s*</span>`)

// Lookup returns the Wubi codes for a pinyin syllable.
func Lookup(pinyin string) ([]Row, error) {
	url := "https://wubi.xuelai.com/search/" + pinyin
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	html, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	matches := rowRe.FindAllStringSubmatch(string(html), -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no wubi code found for %q", pinyin)
	}

	rows := make([]Row, 0, len(matches))
	for _, m := range matches {
		rows = append(rows, Row{
			Char:   strings.TrimSpace(m[2]),
			Code:   strings.TrimSpace(m[4]),
			Pinyin: strings.Join(strings.Fields(m[3]), ""),
		})
	}
	return rows, nil
}

// SourceURL is the page a lookup hit, for reference output.
func SourceURL(pinyin string) string {
	return "https://wubi.xuelai.com/search/" + pinyin
}
