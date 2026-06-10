package services

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type StreamService struct{}

var (
	concurrencyMap = sync.Map{}
	concurrencyMu  sync.Mutex
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

func (s *StreamService) CountTokens(messages []ChatMessage) int64 {
	total := 0
	for _, msg := range messages {
		total += len([]rune(msg.Content))
	}
	return int64(total)
}

func (s *StreamService) ProxyStream(w http.ResponseWriter, r *http.Request, apiURL, apiKey, modelName string, channelID uint, maxConcurrency int) {
	if !s.acquireConcurrency(channelID, maxConcurrency) {
		http.Error(w, `{"error":{"message":"渠道并发已满，请稍后重试"}}`, http.StatusTooManyRequests)
		return
	}
	defer s.releaseConcurrency(channelID)

	var chatReq ChatRequest
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	json.Unmarshal(body, &chatReq)

	isStream := chatReq.Stream
	inputTokens := s.CountTokens(chatReq.Messages)
	chatReq.Stream = true

	jsonBody, _ := json.Marshal(chatReq)
	url := endpointURL(apiURL, "chat/completions")

	client := &http.Client{Timeout: 300 * time.Second}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		http.Error(w, `{"error":{"message":"创建请求失败"}}`, http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":{"message":"请求失败: %v"}}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		errBody, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(errBody)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	reader := bufio.NewReader(resp.Body)
	var outputContent strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			break
		}

		if !isStream {
			w.Write([]byte(line))
			flusher.Flush()
		}

		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			data = strings.TrimSpace(data)
			if data == "[DONE]" {
				break
			}
			var chunk map[string]interface{}
			if json.Unmarshal([]byte(data), &chunk) == nil {
				if choices, ok := chunk["choices"].([]interface{}); ok && len(choices) > 0 {
					if choice, ok := choices[0].(map[string]interface{}); ok {
						if delta, ok := choice["delta"].(map[string]interface{}); ok {
							if content, ok := delta["content"].(string); ok {
								outputContent.WriteString(content)
							}
						}
					}
				}
			}
			if isStream {
				w.Write([]byte(line + "\n"))
				flusher.Flush()
			}
		}
	}

	if isStream {
		w.Write([]byte("data: [DONE]\n\n"))
		flusher.Flush()
	}

	outputTokens := s.CountTokens([]ChatMessage{{Content: outputContent.String()}})

	_ = inputTokens
	_ = outputTokens
}

func (s *StreamService) ProxyNonStream(w http.ResponseWriter, r *http.Request, apiURL, apiKey string, channelID uint, maxConcurrency int) (int64, int64, int, error) {
	if !s.acquireConcurrency(channelID, maxConcurrency) {
		return 0, 0, 0, fmt.Errorf("渠道并发已满")
	}
	defer s.releaseConcurrency(channelID)

	body, _ := io.ReadAll(r.Body)
	r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))

	var chatReq ChatRequest
	json.Unmarshal(body, &chatReq)

	inputTokens := s.CountTokens(chatReq.Messages)
	chatReq.Stream = false

	jsonBody, _ := json.Marshal(chatReq)
	url := endpointURL(apiURL, "chat/completions")

	client := &http.Client{Timeout: 300 * time.Second}
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	startTime := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return inputTokens, 0, 0, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	responseTime := time.Since(startTime).Milliseconds()

	if resp.StatusCode != 200 {
		return inputTokens, 0, int(responseTime), fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	json.Unmarshal(respBody, &result)

	outputTokens := int64(0)
	if usage, ok := result["usage"].(map[string]interface{}); ok {
		if ct, ok := usage["completion_tokens"].(float64); ok {
			outputTokens = int64(ct)
		}
	} else {
		if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if msg, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := msg["content"].(string); ok {
						outputTokens = int64(len([]rune(content)))
					}
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(respBody)

	return inputTokens, outputTokens, int(responseTime), nil
}

func (s *StreamService) acquireConcurrency(channelID uint, max int) bool {
	concurrencyMu.Lock()
	defer concurrencyMu.Unlock()
	val, _ := concurrencyMap.LoadOrStore(channelID, int64(0))
	current := val.(int64)
	if int(current) >= max {
		return false
	}
	concurrencyMap.Store(channelID, current+1)
	return true
}

func (s *StreamService) releaseConcurrency(channelID uint) {
	concurrencyMu.Lock()
	defer concurrencyMu.Unlock()
	if val, ok := concurrencyMap.Load(channelID); ok {
		current := val.(int64)
		if current > 0 {
			concurrencyMap.Store(channelID, current-1)
		}
	}
}
