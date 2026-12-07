package services

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var summarizerClient = &http.Client{
	Timeout: 120 * time.Second,
}

// GradioResponse represents the initial response from the Gradio API.
type GradioResponse struct {
	EventID string `json:"event_id"`
}

// GetSummarizer sends text to a summarization service and returns the summarized text.
func GetSummarizer(text string) (string, error) {
	baseURL := os.Getenv("TEXT_SUMMARIZER_URL")
	modelType := os.Getenv("TEXT_SUMMARIZER_MODEL_TYPE")
	hfToken := os.Getenv("HF_TOKEN")

	url := baseURL + "v2/summarize"

	requestBody, err := json.Marshal(map[string]string{
		"text":  text,
		"model": modelType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(requestBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+hfToken)

	resp, err := summarizerClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gradio HTTP error: %d", resp.StatusCode)
	}

	var result GradioResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if result.EventID == "" {
		return "", errors.New("no event found")
	}

	return getResult(result.EventID, baseURL, hfToken)
}

func getResult(eventID, baseURL, hfToken string) (string, error) {
	url := baseURL + "summarize/" + eventID

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create result request: %w", err)
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+hfToken)

	resp, err := summarizerClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send result request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gradio HTTP error: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	// Gradio event streams can be large, increase buffer size.
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)

	var event string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		}

		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))

			switch event {
			case "complete":
				var result []string
				if err := json.Unmarshal([]byte(data), &result); err != nil {
					return "", fmt.Errorf("failed to unmarshal completion data: %w", err)
				}

				if len(result) > 0 {
					return result[0], nil
				}

				return "", errors.New("empty result from Gradio")

			case "error":
				return "", fmt.Errorf("gradio error: %s", data)
			}
		}

		if line == "" {
			event = ""
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("scanner error while reading event stream: %w", err)
	}

	return "", errors.New("no result received from event stream")
}
