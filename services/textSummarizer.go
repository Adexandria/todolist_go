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

type GradioResponse struct {
	EventId string `json:"event_id"`
}

func GetSummarizer(text string) (string, error) {
	baseUrl := os.Getenv("TEXT_SUMMARIZER_URL")
	modelType := os.Getenv("TEXT_SUMMARIZER_MODEL_TYPE")

	url := baseUrl + "v2/summarize"

	requestBody, err := json.Marshal(map[string]string{
		"text":  text,
		"model": modelType,
	})
	if err != nil {
		fmt.Println(err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(requestBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	req.Header.Set("Authorization", "Bearer "+os.Getenv("HF_TOKEN"))

	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gradio HTTP error: %d", resp.StatusCode)
	}

	var result GradioResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println(err)
	}

	if result.EventId == "" {
		return "", errors.New("no event found")
	}
	return getResult(result.EventId)
}

func getResult(eventID string) (string, error) {
	baseUrl := os.Getenv("TEXT_SUMMARIZER_URL")

	url := baseUrl + "summarize/" + eventID

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("HF_TOKEN"))

	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gradio HTTP error: %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)

	var event string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(
				strings.TrimPrefix(line, "event:"),
			)
		}

		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(
				strings.TrimPrefix(line, "data:"),
			)

			switch event {
			case "complete":
				var result []string

				err := json.Unmarshal([]byte(data), &result)
				if err != nil {
					return "", err
				}

				if len(result) > 0 {
					return result[0], nil
				}

				return "", fmt.Errorf("empty result")

			case "error":
				return "", fmt.Errorf("Gradio error: %s", data)
			}
		}

		if line == "" {
			event = ""
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("no result received")
}
