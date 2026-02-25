package openrouter

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

// Client wraps the OpenRouter API for Gemini audio transcription.
type Client struct {
	httpClient *resty.Client
	apiKey     string
	logger     *zap.Logger
}

// New creates an OpenRouter client with the given API key, timeout, and optional proxy URL.
// proxyURL format: "http://host:port" or "socks5://host:port". Empty string disables proxy.
// logger may be nil, in which case a no-op logger is used.
func New(apiKey string, timeoutSeconds int, proxyURL string, logger *zap.Logger) *Client {
	if logger == nil {
		logger = zap.NewNop()
	}
	rc := resty.New().
		SetBaseURL("https://openrouter.ai/api/v1").
		SetTimeout(time.Duration(timeoutSeconds)*time.Second).
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json")
	if proxyURL != "" {
		rc.SetProxy(proxyURL)
	}
	return &Client{httpClient: rc, apiKey: apiKey, logger: logger}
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
3. For each subtitle segment, the "text" field must contain BOTH the original transcription and its Chinese translation, formatted exactly as:
   (original text)\nChinese translation
   For example, if the original is Japanese "こんにちは", the text field should be: "(こんにちは)\n你好"
   If the audio is already in Chinese, still use the same format: "(原文)\n原文"
4. Return the result as a JSON object with this exact structure:
{
  "speakers": [{"id": "S1", "name": "说话人1"}, {"id": "S2", "name": "说话人2"}],
  "subtitles": [
    {"index": 1, "speakerId": "S1", "text": "(original text)\nChinese translation", "startTime": "00:00:01,000", "endTime": "00:00:03,500"},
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
		"model":  "google/gemini-3.1-pro-preview",
		"stream": false, // disable SSE streaming to get a single JSON response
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

	c.logger.Info("发送请求到 OpenRouter",
		zap.String("model", "google/gemini-3.1-pro-preview"),
		zap.Int("audioBytes", len(audioData)),
	)
	start := time.Now()

	resp, err := c.httpClient.R().
		SetBody(reqBody).
		Post("/chat/completions")

	if err != nil {
		c.logger.Error("OpenRouter 请求失败", zap.Duration("elapsed", time.Since(start)), zap.Error(err))
		return nil, fmt.Errorf("%w: TRANSCRIPTION_TIMEOUT", ErrTranscriptionTimeout)
	}

	c.logger.Info("OpenRouter 响应",
		zap.Int("status", resp.StatusCode()),
		zap.Duration("elapsed", time.Since(start)),
		zap.String("body", string(resp.Body())),
	)

	if resp.StatusCode() == 402 {
		return nil, fmt.Errorf("%w: %s", ErrTranscriptionNoCredits, resp.Body())
	}
	if resp.StatusCode() == 429 {
		return nil, fmt.Errorf("%w: rate limited", ErrTranscriptionFailed)
	}
	if resp.StatusCode() >= 500 {
		return nil, fmt.Errorf("%w: server error %d: %s", ErrTranscriptionFailed, resp.StatusCode(), resp.Body())
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("%w: client error %d: %s", ErrTranscriptionFailed, resp.StatusCode(), resp.Body())
	}

	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Error *struct {
				Message string `json:"message"`
				Code    int    `json:"code"`
			} `json:"error"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(resp.Body(), &apiResp); err != nil {
		return nil, fmt.Errorf("parse api response: %w", err)
	}
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("%w: empty response", ErrTranscriptionFailed)
	}

	// choices[0].error indicates a provider-level error even when HTTP status is 200
	if apiResp.Choices[0].Error != nil {
		e := apiResp.Choices[0].Error
		return nil, fmt.Errorf("%w: provider error %d: %s", ErrTranscriptionFailed, e.Code, e.Message)
	}

	content := apiResp.Choices[0].Message.Content
	if content == "" {
		return nil, fmt.Errorf("%w: empty content in response", ErrTranscriptionFailed)
	}
	content = stripMarkdownCodeBlock(content)
	var result TranscribeResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("parse transcription json: %w\ncontent: %s", err, content)
	}
	return &result, nil
}

var (
	ErrTranscriptionFailed    = fmt.Errorf("TRANSCRIPTION_FAILED")
	ErrTranscriptionTimeout   = fmt.Errorf("TRANSCRIPTION_TIMEOUT")
	ErrTranscriptionNoCredits = fmt.Errorf("TRANSCRIPTION_NO_CREDITS")
)

// stripMarkdownCodeBlock removes ```json ... ``` or ``` ... ``` wrapping that
// models sometimes add despite being instructed to return plain JSON.
func stripMarkdownCodeBlock(s string) string {
	s = strings.TrimSpace(s)
	for _, fence := range []string{"```json", "```"} {
		if strings.HasPrefix(s, fence) {
			s = strings.TrimPrefix(s, fence)
			s = strings.TrimSuffix(s, "```")
			return strings.TrimSpace(s)
		}
	}
	return s
}
