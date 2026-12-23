// Package upload transfers a file to the user's transfer service
// (G_UPLOAD_ENDPOINT, POST multipart "file") with a progress bar and
// automatic retries.
package upload

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/ultrasev/g/internal/config"
)

// Result carries the links returned by the service.
type Result struct {
	URL      string // share page
	Direct   string // direct file link
	Duration time.Duration
	SpeedMBs float64
}

type response struct {
	Success bool `json:"success"`
	Data    struct {
		URL       string `json:"url"`
		DirectURL string `json:"directUrl"`
	} `json:"data"`
}

// progressReader feeds the progress bar while the body is streamed.
type progressReader struct {
	r   io.Reader
	bar *progressbar.ProgressBar
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.bar.Add(n)
	}
	return n, err
}

// Upload sends filePath to the configured endpoint and returns the links.
func Upload(filePath string) (*Result, error) {
	apiURL, err := config.Need("G_UPLOAD_ENDPOINT")
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot access file: %w", err)
	}
	name := filepath.Base(filePath)
	fmt.Fprintf(os.Stderr, "Uploading: %s (%.2f MB)\n", name, float64(info.Size())/1024/1024)

	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	// The whole multipart body is buffered so each retry can send a fresh,
	// correctly sized request (see GetBody below).
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}
	writer.Close()
	payload := buf.Bytes()

	client := &http.Client{Timeout: 30 * time.Minute}
	start := time.Now()

	const maxAttempts = 3
	var body []byte
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		bar := progressbar.NewOptions64(
			int64(len(payload)),
			progressbar.OptionSetDescription("Progress"),
			progressbar.OptionShowBytes(true),
			progressbar.OptionSetWidth(50),
			progressbar.OptionThrottle(65*time.Millisecond),
			progressbar.OptionShowCount(),
			progressbar.OptionOnCompletion(func() { fmt.Fprint(os.Stderr, "\n") }),
			progressbar.OptionSpinnerType(14),
			progressbar.OptionFullWidth(),
			progressbar.OptionSetRenderBlankState(true),
		)

		req, err := http.NewRequest("POST", apiURL, &progressReader{r: bytes.NewReader(payload), bar: bar})
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		// The progress reader hides the buffer's length from net/http, which
		// would otherwise send a chunked body; some edge stacks reject those
		// with EOF. Set it explicitly and expose GetBody for retries.
		req.ContentLength = int64(len(payload))
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(payload)), nil
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("uploading: %w", err)
			if attempt == maxAttempts {
				break
			}
			fmt.Fprintf(os.Stderr, "\nattempt %d/%d failed: %v; retrying...\n", attempt, maxAttempts, err)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		body, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response: %w", err)
		}
		if resp.StatusCode >= 500 && attempt < maxAttempts {
			lastErr = fmt.Errorf("upload failed (HTTP %d): %s", resp.StatusCode, body)
			fmt.Fprintf(os.Stderr, "\nattempt %d/%d failed with HTTP %d; retrying...\n", attempt, maxAttempts, resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("upload failed (HTTP %d): %s", resp.StatusCode, body)
		}
		lastErr = nil
		break
	}
	if lastErr != nil {
		return nil, lastErr
	}

	var out response
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	duration := time.Since(start)
	return &Result{
		URL:      out.Data.URL,
		Direct:   out.Data.DirectURL,
		Duration: duration,
		SpeedMBs: float64(info.Size()) / 1024 / 1024 / duration.Seconds(),
	}, nil
}
