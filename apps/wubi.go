package apps

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

func WubiLookup(pinyin string) error {
	url := "https://wubi.xuelai.com/search/" + pinyin
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %v", err)
	}

	html := string(body)

	// Extract table rows: character from <a>, pinyin from <span>, wubi code from <span class="text-blue-600">
	re := regexp.MustCompile(`<a[^>]*title="([^"]+)">\s*(\S+)\s*</a>[\s\S]*?<span class="text-gray-900">\s*([\s\S]*?)</span>[\s\S]*?<span class="text-blue-600[^"]*">\s*(\S+)\s*</span>`)
	matches := re.FindAllStringSubmatch(html, -1)

	if len(matches) == 0 {
		return fmt.Errorf("未找到「%s」对应的五笔编码", pinyin)
	}

	fmt.Printf("  %-4s  %-10s  %s\n", "汉字", "五笔", "拼音")
	fmt.Println(strings.Repeat("─", 40))
	for _, m := range matches {
		char := strings.TrimSpace(m[2])
		code := strings.TrimSpace(m[4])
		pinyinStr := strings.TrimSpace(strings.Join(strings.Fields(m[3]), ""))
		fmt.Printf("  %-4s  %-10s  %s\n", char, code, pinyinStr)
	}
	fmt.Println(strings.Repeat("─", 40))
	fmt.Println(" " + url)

	return nil
}
