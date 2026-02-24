package openrouter

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-resty/resty/v2"
)

// Client wraps the OpenRouter API for Gemini audio transcription.
type Client struct {
	httpClient *resty.Client
	apiKey     string
}

// New creates an OpenRouter client with the given API key and timeout.
func New(apiKey string, timeoutSeconds int) *Client {
	rc := resty.New().
		SetBaseURL("https://openrouter.ai/api/v1").
		SetTimeout(time.Duration(timeoutSeconds)*time.Second).
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json")
	return &Client{httpClient: rc, apiKey: apiKey}
}

// TranscribeResult holds the parsed transcription output.
type TranscribeResult struct {
	Speakers  []SpeakerResult  `json:"speakers"`
	Subtitles []SubtitleResult `json:"subtitles"`
}

type SpeakerResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SubtitleResult struct {
	Index     int    `json:"index"`
	SpeakerID string `json:"speakerId"`
	Text      string `json:"text"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

const transcriptionPrompt = `Please transcribe this audio file with the following requirements:
1. Identify and label different speakers as S1, S2, S3, etc.
2. Include accurate timestamps for each subtitle segment
3. Return the result as a JSON object with this exact structure:
{
  "speakers": [{"id": "S1", "name": "说话人1"}, {"id": "S2", "name": "说话人2"}],
  "subtitles": [
    {"index": 1, "speakerId": "S1", "text": "...", "startTime": "00:00:01,000", "endTime": "00:00:03,500"},
    ...
  ]
}
Use "HH:MM:SS,mmm" format for timestamps. Return only the JSON object, no markdown.`

// Transcribe sends the audio file to Gemini via OpenRouter and returns the parsed result.
func (c *Client) Transcribe(audioPath string) (*TranscribeResult, error) {
	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		return nil, fmt.Errorf("read audio file: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(audioData)

	reqBody := map[string]interface{}{
		"model": "google/gemini-2.5-pro-preview",
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{"type": "text", "text": transcriptionPrompt},
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": "data:audio/mp3;base64," + encoded,
						},
					},
				},
			},
		},
	}

	resp, err := c.httpClient.R().
		SetBody(reqBody).
		Post("/chat/completions")

	if err != nil {
		return nil, fmt.Errorf("%w: TRANSCRIPTION_TIMEOUT", ErrTranscriptionTimeout)
	}
	if resp.StatusCode() == 429 {
		return nil, fmt.Errorf("%w: rate limited", ErrTranscriptionFailed)
	}
	if resp.StatusCode() >= 500 {
		return nil, fmt.Errorf("%w: server error %d", ErrTranscriptionFailed, resp.StatusCode())
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("%w: client error %d", ErrTranscriptionFailed, resp.StatusCode())
	}

	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(resp.Body(), &apiResp); err != nil {
		return nil, fmt.Errorf("parse api response: %w", err)
	}
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("%w: empty response", ErrTranscriptionFailed)
	}

	content := apiResp.Choices[0].Message.Content
	var result TranscribeResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("parse transcription json: %w", err)
	}
	return &result, nil
}

var (
	ErrTranscriptionFailed  = fmt.Errorf("TRANSCRIPTION_FAILED")
	ErrTranscriptionTimeout = fmt.Errorf("TRANSCRIPTION_TIMEOUT")
)
