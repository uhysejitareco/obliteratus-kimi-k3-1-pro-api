package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	apiKey := os.Getenv("NANOGPT_API_KEY")
	if apiKey == "" {
		log.Fatal("Set NANOGPT_API_KEY first.")
	}

	body := `{
		"model": "obliteratus/kimi-k3.1-pro-obliterated",
		"messages": [
			{"role": "user", "content": "List two benefits of API request timeouts."}
		]
	}`
	url := "https://api.nano-gpt.com/api/v1/chat/completions"
	request, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		details, err := io.ReadAll(io.LimitReader(response.Body, 4096))
		if err != nil {
			log.Fatalf("HTTP %d (%v)", response.StatusCode, err)
		}
		log.Fatalf("HTTP %d: %s", response.StatusCode, details)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}
	if len(result.Choices) == 0 {
		log.Fatal("The response contains no choices.")
	}
	fmt.Println(result.Choices[0].Message.Content)
}
