package apps

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	gio "gitlab.com/slippery/gofast/io"
)

type Data struct {
	Content      interface{} `json:"content"`
	Status       string      `json:"status"`
	ID           int         `json:"id"`
	Key          string      `json:"key"`
	Created_time string      `json:"created_time"`
}

func withRetry(retryCount int, f func() error) func() error {
	return func() error {
		var err error
		for i := 0; i < retryCount; i++ {
			err = f()
			if err == nil {
				return nil
			}
			gio.Logger.Info("retrying after 1 second")
			time.Sleep(1 * time.Second)
		}
		return err
	}
}

func (d Data) String() string {
	content, ok := d.Content.(map[string]interface{})
	if !ok {
		return "Invalid content"
	}

	title := content["title"]
	url := content["short_url"]
	// title left align with 20 spaces, url left align with 40 spaces
	return fmt.Sprintf("Url %-20s , Title %-40s", url, title)
}

// Ddys lists ddys video tasks using the G_DDYS_TOKEN setting.
func Ddys() error {
	token, err := Need("G_DDYS_TOKEN")
	if err != nil {
		return err
	}
	return withRetry(5, func() error { return listTasks(token) })()
}

func listTasks(token string) error {
	endpoint, err := Need("G_DDYS_ENDPOINT")
	if err != nil {
		return err
	}
	client := &http.Client{}
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)

	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	var data []Data
	err = json.Unmarshal(body, &data)
	if err != nil {
		fmt.Println(err)
		return err
	}

	var filteredData []Data
	for _, d := range data {
		if d.Key == "ddys-videos" {
			filteredData = append(filteredData, d)
		}
	}

	sort.Slice(filteredData, func(i, j int) bool {
		return filteredData[i].Created_time > filteredData[j].Created_time
	})

	for _, d := range filteredData {
		fmt.Println(d)
	}
	return nil
}
