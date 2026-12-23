package apps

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
)

type UploadResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Size        int64  `json:"size"`
		ContentType string `json:"contentType"`
		UploadedAt  string `json:"uploadedAt"`
		ExpiresAt   string `json:"expiresAt"`
		URL         string `json:"url"`
		DirectURL   string `json:"directUrl"`
	} `json:"data"`
}

// ProgressReader wraps an io.Reader and updates a progress bar as data is read
type ProgressReader struct {
	reader io.Reader
	bar    *progressbar.ProgressBar
}

func (pr *ProgressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	if n > 0 {
		pr.bar.Add(n)
	}
	return n, err
}

// Upload uploads a file to the transfer service at G_UPLOAD_ENDPOINT
// (POST multipart "file") and prints the share link.
func Upload(filePath string) error {
	apiURL, err := Need("G_UPLOAD_ENDPOINT")
	if err != nil {
		return err
	}

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("error accessing file: %v", err)
	}

	fileName := filepath.Base(filePath)
	fileSize := fileInfo.Size()

	fmt.Printf("Uploading: %s (%.2f MB)\n", fileName, float64(fileSize)/1024/1024)

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return fmt.Errorf("error creating form file: %v", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("error writing file to buffer: %v", err)
	}
	writer.Close()

	// The whole multipart body is already in memory, so keep the payload
	// to build a fresh request (and body) for each attempt.
	payload := buf.Bytes()

	client := &http.Client{
		Timeout: 30 * time.Minute,
	}

	startTime := time.Now()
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
			progressbar.OptionOnCompletion(func() {
				fmt.Fprint(os.Stderr, "\n")
			}),
			progressbar.OptionSpinnerType(14),
			progressbar.OptionFullWidth(),
			progressbar.OptionSetRenderBlankState(true),
		)

		progressReader := &ProgressReader{
			reader: bytes.NewReader(payload),
			bar:    bar,
		}

		req, err := http.NewRequest("POST", apiURL, progressReader)
		if err != nil {
			return fmt.Errorf("error creating request: %v", err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		// ProgressReader hides the *bytes.Buffer from http.NewRequest, so
		// without this Go sends an unknown-length (chunked) body. curl
		// sends a known Content-Length, and some edge/origin handling
		// (Cloudflare -> Next.js here) resets such uploads with EOF
		// before any byte is accepted. Set it explicitly (the pre-
		// refactor code did), and expose GetBody so the transport can
		// replay the body on a retry.
		req.ContentLength = int64(len(payload))
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(payload)), nil
		}

		resp, err := client.Do(req)
		if err != nil {
			// Transient resets (e.g. Post ...: EOF at 0%) surface here;
			// the server deduplicates by content, so re-uploading the
			// same payload on a fresh connection is safe.
			lastErr = fmt.Errorf("error uploading: %v", err)
			if attempt == maxAttempts {
				break
			}
			fmt.Fprintf(os.Stderr, "\nupload attempt %d/%d failed: %v; retrying...\n", attempt, maxAttempts, err)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		body, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("error reading response: %v", err)
		}
		if resp.StatusCode >= 500 && attempt < maxAttempts {
			lastErr = fmt.Errorf("upload failed (HTTP %d): %s", resp.StatusCode, string(body))
			fmt.Fprintf(os.Stderr, "\nupload attempt %d/%d failed with HTTP %d; retrying...\n", attempt, maxAttempts, resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("upload failed (HTTP %d): %s", resp.StatusCode, string(body))
		}
		lastErr = nil
		break
	}
	duration := time.Since(startTime)
	if lastErr != nil {
		return lastErr
	}

	var uploadResp UploadResponse
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	speedMBps := float64(fileSize) / 1024 / 1024 / duration.Seconds()

	fmt.Printf("[OK] Upload complete\n")
	fmt.Printf("     URL: %s\n", uploadResp.Data.URL)
	fmt.Printf("  Direct: %s\n", uploadResp.Data.DirectURL)
	fmt.Printf("    Time: %v (%.2f MB/s)\n", duration.Round(time.Millisecond), speedMBps)

	return nil
}
