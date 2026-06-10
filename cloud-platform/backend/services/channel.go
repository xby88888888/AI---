package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ChannelService struct{}

type TestResult struct {
	Success      bool     `json:"success"`
	Message      string   `json:"message"`
	Models       int      `json:"models"`
	OutputType   string   `json:"output_type"`
	Stream       bool     `json:"stream"`
	Images       []string `json:"images,omitempty"`
	Videos       []string `json:"videos,omitempty"`
	RawResponse  string   `json:"raw_response,omitempty"`
	InputTokens  int64    `json:"input_tokens"`
	OutputTokens int64    `json:"output_tokens"`
	CacheTokens  int64    `json:"cache_tokens"`
	ImageCount   int64    `json:"image_count"`
	VideoCount   int64    `json:"video_count"`
	Cost         float64  `json:"cost"`
}

type OpenAIModel struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

type OpenAIModelList struct {
	Object string        `json:"object"`
	Data   []OpenAIModel `json:"data"`
}

func endpointURL(apiURL, endpoint string) string {
	base := strings.TrimRight(strings.TrimSpace(apiURL), "/")
	endpoint = strings.Trim(endpoint, "/")
	known := []string{
		"/chat/completions",
		"/images/generations",
		"/videos/generations",
		"/models",
	}
	for _, suffix := range known {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimRight(strings.TrimSuffix(base, suffix), "/")
			break
		}
	}
	return base + "/" + endpoint
}

func (s *ChannelService) TestConnection(apiURL, apiKey string, timeout int) *TestResult {
	result := &TestResult{Success: false, Message: "", Models: 0}

	url := endpointURL(apiURL, "models")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		result.Message = fmt.Sprintf("创建请求失败: %v", err)
		return result
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		result.Message = fmt.Sprintf("连接失败: %v", err)
		return result
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Message = fmt.Sprintf("读取响应失败: %v", err)
		return result
	}

	if resp.StatusCode != 200 {
		var errResp map[string]interface{}
		json.Unmarshal(body, &errResp)
		msg := fmt.Sprintf("API返回错误 HTTP %d", resp.StatusCode)
		if errMsg, ok := errResp["error"]; ok {
			msg = fmt.Sprintf("%v", errMsg)
		}
		result.Message = msg + " | 响应: " + string(body)
		return result
	}

	var modelList OpenAIModelList
	if err := json.Unmarshal(body, &modelList); err != nil {
		result.Message = fmt.Sprintf("解析响应失败: %v", err)
		return result
	}

	result.Success = true
	result.Models = len(modelList.Data)
	result.Message = fmt.Sprintf("连接成功，共 %d 个模型", len(modelList.Data))
	return result
}

func (s *ChannelService) FetchModels(apiURL, apiKey string, timeout int) ([]OpenAIModel, error) {
	url := endpointURL(apiURL, "models")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var modelList OpenAIModelList
	if err := json.Unmarshal(body, &modelList); err != nil {
		return nil, err
	}
	return modelList.Data, nil
}

func (s *ChannelService) TestModel(apiURL, apiKey, modelName string, timeout int) *TestResult {
	return s.ChatModel(apiURL, apiKey, modelName, "hi", 5, timeout)
}

func (s *ChannelService) ChatModel(apiURL, apiKey, modelName, message string, maxTokens, timeout int) *TestResult {
	result := s.ChatModelWithMessages(apiURL, apiKey, modelName, message, nil, maxTokens, timeout)
	if !result.Success && isStreamUnsupported(result.RawResponse, result.Message) {
		fallback := s.chatModelRequestWithMessages(apiURL, apiKey, modelName, message, nil, maxTokens, timeout, false)
		fallback.RawResponse = "[stream fallback]\n" + fallback.RawResponse
		return fallback
	}
	return result
}

func (s *ChannelService) ChatModelWithMessages(apiURL, apiKey, modelName, message string, messages []ChatMessage, maxTokens, timeout int) *TestResult {
	return s.chatModelRequestWithMessages(apiURL, apiKey, modelName, message, messages, maxTokens, timeout, true)
}

func (s *ChannelService) ChatModelStream(apiURL, apiKey, modelName, message string, maxTokens, timeout int, onLine func(string)) *TestResult {
	return s.ChatModelStreamWithMessages(apiURL, apiKey, modelName, message, nil, maxTokens, timeout, onLine)
}

func (s *ChannelService) ChatModelStreamWithMessages(apiURL, apiKey, modelName, message string, messages []ChatMessage, maxTokens, timeout int, onLine func(string)) *TestResult {
	var raw strings.Builder
	result := &TestResult{Success: false, Message: "", Models: 0, Stream: true, OutputType: "chat"}
	if message == "" {
		message = "hi"
	}
	if maxTokens <= 0 {
		maxTokens = 512
	}

	url := endpointURL(apiURL, "chat/completions")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	if len(messages) == 0 {
		messages = []ChatMessage{{Role: "user", Content: message}}
	}
	reqBody := map[string]interface{}{
		"model":      modelName,
		"messages":   messages,
		"max_tokens": maxTokens,
		"stream":     true,
	}
	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		result.Message = fmt.Sprintf("创建请求失败: %v", err)
		return result
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := client.Do(req)
	if err != nil {
		result.Message = requestErrorMessage(err, timeout)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		raw.Write(body)
		result.RawResponse = raw.String()
		result.Message = fmt.Sprintf("请求失败 HTTP %d | 响应: %s", resp.StatusCode, result.RawResponse)
		return result
	}
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			chunk := string(buf[:n])
			raw.WriteString(chunk)
			if onLine != nil {
				onLine(chunk)
			}
		}
		if err != nil {
			break
		}
	}
	result.RawResponse = raw.String()
	if isStreamUnsupported(result.RawResponse, "") {
		return s.ChatModel(apiURL, apiKey, modelName, message, maxTokens, timeout)
	}
	okResp, isStream := parseJSONOrSSE([]byte(result.RawResponse))
	result.Stream = isStream
	applyUsage(okResp, result)
	result.Message = extractAssistantMessage(okResp)
	result.ImageCount = countImagesInResponse(okResp)
	result.Images = extractImagesFromResponse(okResp)
	result.VideoCount = countVideosInResponse(okResp)
	result.Videos = extractVideosFromResponse(okResp)
	if result.ImageCount > 0 {
		result.OutputType = "image"
	}
	if result.VideoCount > 0 {
		result.OutputType = "video"
	}
	result.Success = result.Message != "" || result.InputTokens+result.OutputTokens+result.CacheTokens > 0 || result.ImageCount > 0 || result.VideoCount > 0
	if result.Message == "" && result.Success {
		result.Message = "模型返回成功，已记录用量"
	}
	if !result.Success {
		result.Message = "模型未返回文本、图片、视频或用量数据"
	}
	return result
}

func (s *ChannelService) chatModelRequest(apiURL, apiKey, modelName, message string, maxTokens, timeout int, stream bool) *TestResult {
	return s.chatModelRequestWithMessages(apiURL, apiKey, modelName, message, nil, maxTokens, timeout, stream)
}

func (s *ChannelService) chatModelRequestWithMessages(apiURL, apiKey, modelName, message string, messages []ChatMessage, maxTokens, timeout int, stream bool) *TestResult {
	result := &TestResult{Success: false, Message: "", Models: 0}
	if message == "" {
		message = "hi"
	}
	if maxTokens <= 0 {
		maxTokens = 512
	}

	url := endpointURL(apiURL, "chat/completions")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	if len(messages) == 0 {
		messages = []ChatMessage{{Role: "user", Content: message}}
	}

	reqBody := map[string]interface{}{
		"model":      modelName,
		"messages":   messages,
		"max_tokens": maxTokens,
		"stream":     stream,
	}

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		result.Message = fmt.Sprintf("创建请求失败: %v", err)
		return result
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Message = requestErrorMessage(err, timeout)
		return result
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	result.RawResponse = string(body)

	if resp.StatusCode == 200 {
		okResp, isStream := parseJSONOrSSE(body)
		result.Stream = isStream
		result.OutputType = "chat"
		applyUsage(okResp, result)
		result.ImageCount = countImagesInResponse(okResp)
		result.Images = extractImagesFromResponse(okResp)
		result.VideoCount = countVideosInResponse(okResp)
		result.Videos = extractVideosFromResponse(okResp)
		if result.ImageCount > 0 {
			result.OutputType = "image"
		}
		if result.VideoCount > 0 {
			result.OutputType = "video"
		}
		result.Success = true
		result.Message = extractAssistantMessage(okResp)
		if result.Message == "" {
			if result.ImageCount > 0 {
				result.Message = "模型返回图片"
			} else if result.VideoCount > 0 {
				result.Message = "模型返回视频"
			} else if result.InputTokens+result.OutputTokens+result.CacheTokens > 0 {
				result.Message = "模型返回成功，已记录用量"
			} else {
				result.Success = false
				result.Message = "模型未返回文本、图片、视频或用量数据"
			}
		}
	} else {
		var errResp map[string]interface{}
		json.Unmarshal(body, &errResp)
		msg := fmt.Sprintf("请求失败 HTTP %d", resp.StatusCode)
		if errMsg, ok := errResp["error"]; ok {
			if errMap, ok := errMsg.(map[string]interface{}); ok {
				msg = fmt.Sprintf("%v", errMap["message"])
			} else {
				msg = fmt.Sprintf("%v", errMsg)
			}
		}
		result.Message = msg + " | 响应: " + string(body)
	}
	return result
}

func isStreamUnsupported(raw, message string) bool {
	text := strings.ToLower(raw + "\n" + message)
	return strings.Contains(text, "stream") && (strings.Contains(text, "not support") || strings.Contains(text, "not_supported") || strings.Contains(text, "unsupported") || strings.Contains(text, "不支持"))
}

func parseJSONOrSSE(body []byte) (map[string]interface{}, bool) {
	var resp map[string]interface{}
	if json.Unmarshal(body, &resp) == nil {
		return resp, false
	}
	merged := map[string]interface{}{}
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var chunk map[string]interface{}
		if json.Unmarshal([]byte(payload), &chunk) != nil {
			continue
		}
		mergeSSEChunk(merged, chunk)
	}
	return merged, true
}

func mergeSSEChunk(dst, chunk map[string]interface{}) {
	for _, key := range []string{"id", "object", "created", "model", "system_fingerprint"} {
		if _, exists := dst[key]; !exists {
			if v, ok := chunk[key]; ok {
				dst[key] = v
			}
		}
	}
	if usage, ok := chunk["usage"].(map[string]interface{}); ok {
		dst["usage"] = usage
	}
	choices, _ := dst["choices"].([]interface{})
	if chunkChoices, ok := chunk["choices"].([]interface{}); ok {
		choices = append(choices, chunkChoices...)
		dst["choices"] = choices
	}
}

func extractAssistantMessage(resp map[string]interface{}) string {
	choices, ok := resp["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return ""
	}
	choice, ok := choices[0].(map[string]interface{})
	if !ok {
		return ""
	}
	if msg, ok := choice["message"].(map[string]interface{}); ok {
		if content, ok := msg["content"].(string); ok {
			return content
		}
	}
	var builder strings.Builder
	if delta, ok := choice["delta"].(map[string]interface{}); ok {
		if content, ok := delta["content"].(string); ok {
			builder.WriteString(content)
		}
	}
	for _, rawChoice := range choices {
		choice, ok := rawChoice.(map[string]interface{})
		if !ok {
			continue
		}
		if delta, ok := choice["delta"].(map[string]interface{}); ok {
			if content, ok := delta["content"].(string); ok {
				builder.WriteString(content)
			}
		}
	}
	if builder.Len() > 0 {
		return builder.String()
	}
	return ""
}

func (s *ChannelService) TestImageModel(apiURL, apiKey, modelName string, timeout int) *TestResult {
	return s.ImageModel(apiURL, apiKey, modelName, "test", 1, "1024x1024", timeout)
}

func (s *ChannelService) TestVideoModel(apiURL, apiKey, modelName string, timeout int) *TestResult {
	return s.VideoModel(apiURL, apiKey, modelName, "test video", timeout)
}

func (s *ChannelService) ImageModel(apiURL, apiKey, modelName, prompt string, n int, size string, timeout int) *TestResult {
	return s.ImageModelWithProgress(apiURL, apiKey, modelName, prompt, n, size, timeout, nil)
}

func (s *ChannelService) ImageModelWithReferences(apiURL, apiKey, modelName, prompt string, n int, size string, referenceImages []string, timeout int) *TestResult {
	return s.imageModelRequest(apiURL, apiKey, modelName, prompt, n, size, "", "", "", referenceImages, timeout, nil)
}

func (s *ChannelService) ImageModelOpenAI(apiURL, apiKey, modelName, prompt string, n int, size string, aspectRatio string, responseFormat string, image string, images []string, timeout int) *TestResult {
	return s.imageModelRequest(apiURL, apiKey, modelName, prompt, n, size, aspectRatio, responseFormat, image, images, timeout, nil)
}

func (s *ChannelService) ImageModelWithProgress(apiURL, apiKey, modelName, prompt string, n int, size string, timeout int, onProgress func(*TestResult, int)) *TestResult {
	return s.imageModelRequest(apiURL, apiKey, modelName, prompt, n, size, "", "", "", nil, timeout, onProgress)
}

func (s *ChannelService) imageModelRequest(apiURL, apiKey, modelName, prompt string, n int, size string, aspectRatio string, responseFormat string, image string, images []string, timeout int, onProgress func(*TestResult, int)) *TestResult {
	result := &TestResult{Success: false, Message: ""}
	if prompt == "" {
		prompt = "test"
	}
	if n <= 0 {
		n = 1
	}
	if size == "" {
		size = "1024x1024"
	}

	url := endpointURL(apiURL, "images/generations")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	if onProgress != nil {
		onProgress(result, 20)
	}

	reqBody := map[string]interface{}{
		"model":  modelName,
		"prompt": prompt,
		"n":      n,
	}
	if strings.TrimSpace(size) != "" {
		reqBody["size"] = strings.TrimSpace(size)
	}
	if strings.TrimSpace(aspectRatio) != "" {
		reqBody["aspect_ratio"] = strings.TrimSpace(aspectRatio)
	}
	if strings.TrimSpace(responseFormat) != "" {
		reqBody["response_format"] = strings.TrimSpace(responseFormat)
	} else {
		reqBody["response_format"] = "url"
	}
	addOpenAIImageFields(reqBody, image, images)

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		result.Message = fmt.Sprintf("创建请求失败: %v", err)
		return result
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		result.Message = requestErrorMessage(err, timeout)
		return result
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	result.RawResponse = string(body)
	if onProgress != nil {
		onProgress(result, 35)
	}

	if resp.StatusCode == 200 {
		var okResp map[string]interface{}
		json.Unmarshal(body, &okResp)
		result.Success = true
		result.OutputType = "image"
		applyUsage(okResp, result)
		result.ImageCount = countImagesInResponse(okResp)
		result.Images = extractImagesFromResponse(okResp)
		if result.ImageCount <= 0 && asyncImagePending(okResp) {
			result.Success = false
			result.Message = "图片任务已提交，上游仍在处理中"
			if onProgress != nil {
				onProgress(result, pollProgress(okResp, 35))
			}
			return result
		}
		if result.ImageCount <= 0 {
			result.Success = false
			if extractTaskID(okResp) != "" {
				result.Message = "图片任务已提交，上游仍在处理中"
			} else {
				result.Message = "图片模型未返回图片数据"
			}
		} else {
			result.Message = "图片生成成功"
		}
	} else {
		var errResp map[string]interface{}
		json.Unmarshal(body, &errResp)
		msg := fmt.Sprintf("请求失败 HTTP %d", resp.StatusCode)
		if errMsg, ok := errResp["error"]; ok {
			if errMap, ok := errMsg.(map[string]interface{}); ok {
				msg = fmt.Sprintf("%v", errMap["message"])
			} else {
				msg = fmt.Sprintf("%v", errMsg)
			}
		}
		result.Message = msg + " | 响应: " + string(body)
	}
	return result
}

func (s *ChannelService) VideoModel(apiURL, apiKey, modelName, prompt string, timeout int) *TestResult {
	return s.VideoModelWithProgress(apiURL, apiKey, modelName, prompt, timeout, nil)
}

func (s *ChannelService) VideoModelWithReferences(apiURL, apiKey, modelName, prompt string, size string, referenceImages []string, timeout int) *TestResult {
	return s.videoModelRequest(apiURL, apiKey, modelName, prompt, size, "", "", "", referenceImages, timeout, nil)
}

func (s *ChannelService) VideoModelWithOpenAIImages(apiURL, apiKey, modelName, prompt string, size string, aspectRatio string, duration string, image string, images []string, timeout int) *TestResult {
	return s.videoModelRequest(apiURL, apiKey, modelName, prompt, size, aspectRatio, duration, image, images, timeout, nil)
}

func (s *ChannelService) VideoModelWithProgress(apiURL, apiKey, modelName, prompt string, timeout int, onProgress func(*TestResult, int)) *TestResult {
	return s.videoModelRequest(apiURL, apiKey, modelName, prompt, "", "", "", "", nil, timeout, onProgress)
}

func (s *ChannelService) videoModelRequest(apiURL, apiKey, modelName, prompt string, size string, aspectRatio string, duration string, image string, images []string, timeout int, onProgress func(*TestResult, int)) *TestResult {
	result := &TestResult{Success: false, Message: "", OutputType: "video"}
	if prompt == "" {
		prompt = "test video"
	}

	url := endpointURL(apiURL, "videos/generations")
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	if onProgress != nil {
		onProgress(result, 20)
	}
	reqBody := map[string]interface{}{
		"model":  modelName,
		"prompt": prompt,
	}
	if strings.TrimSpace(size) != "" {
		reqBody["size"] = strings.TrimSpace(size)
	}
	if strings.TrimSpace(aspectRatio) != "" {
		reqBody["aspect_ratio"] = strings.TrimSpace(aspectRatio)
	}
	if seconds, ok := normalizeVideoSeconds(duration); ok {
		reqBody["duration"] = seconds
		reqBody["seconds"] = seconds
	}
	addOpenAIImageFields(reqBody, image, images)

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		result.Message = fmt.Sprintf("创建请求失败: %v", err)
		return result
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		result.Message = requestErrorMessage(err, timeout)
		return result
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	result.RawResponse = string(body)
	if onProgress != nil {
		onProgress(result, 35)
	}
	var okResp map[string]interface{}
	json.Unmarshal(body, &okResp)

	if resp.StatusCode == 200 || resp.StatusCode == 201 || resp.StatusCode == 202 {
		applyUsage(okResp, result)
		result.Videos = extractVideoGenerationURLs(okResp)
		result.VideoCount = int64(len(result.Videos))
		if result.VideoCount <= 0 && (resp.StatusCode == 202 || asyncVideoPending(okResp)) {
			result.Success = false
			result.Message = "视频任务已提交，上游仍在处理中"
			if onProgress != nil {
				onProgress(result, pollProgress(okResp, 35))
			}
			return result
		}
		if result.VideoCount <= 0 {
			result.Success = false
			if result.Message == "" {
				result.Message = "视频模型未返回视频数据"
			}
		} else {
			result.Success = true
			result.Message = "视频生成成功"
		}
	} else {
		msg := fmt.Sprintf("请求失败 HTTP %d", resp.StatusCode)
		if errMsg, ok := okResp["error"]; ok {
			if errMap, ok := errMsg.(map[string]interface{}); ok {
				msg = fmt.Sprintf("%v", errMap["message"])
			} else {
				msg = fmt.Sprintf("%v", errMsg)
			}
		}
		result.Message = msg + " | 响应: " + string(body)
	}
	return result
}

func normalizeVideoSeconds(value string) (int, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimSuffix(value, "seconds")
	value = strings.TrimSuffix(value, "second")
	value = strings.TrimSuffix(value, "secs")
	value = strings.TrimSuffix(value, "sec")
	value = strings.TrimSuffix(value, "秒")
	value = strings.TrimSuffix(value, "s")
	value = strings.TrimSpace(value)
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return 0, false
	}
	return seconds, true
}

func addOpenAIImageFields(reqBody map[string]interface{}, image string, imageList []string) {
	images := make([]string, 0, len(imageList)+1)
	if strings.TrimSpace(image) != "" {
		images = append(images, strings.TrimSpace(image))
	}
	for _, img := range imageList {
		img = strings.TrimSpace(img)
		if img != "" {
			images = append(images, img)
		}
	}
	if len(images) == 0 {
		return
	}
	if len(images) == 1 {
		reqBody["image"] = images[0]
		return
	}
	reqBody["images"] = images
}

func (s *ChannelService) pollImageTask(apiURL, apiKey string, firstResp map[string]interface{}, timeout int, onProgress func(*TestResult, int)) *TestResult {
	result := &TestResult{Success: false, OutputType: "image"}
	taskID := extractTaskID(firstResp)
	if taskID == "" {
		result.Message = "图片任务已提交，但响应中没有任务ID"
		return result
	}
	if timeout <= 0 {
		timeout = 300
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	client := &http.Client{Timeout: 30 * time.Second}
	paths := asyncTaskPollPaths(apiURL, taskID, "images")
	for time.Now().Before(deadline) {
		for _, url := range paths {
			data, raw, ok := pollJSON(client, apiKey, url)
			if raw != "" {
				result.RawResponse += raw + "\n"
			}
			if !ok {
				continue
			}
			applyUsage(data, result)
			result.Images = extractImagesFromResponse(data)
			result.ImageCount = int64(len(result.Images))
			if result.ImageCount > 0 {
				result.Success = true
				result.Message = "图片生成成功"
				if onProgress != nil {
					onProgress(result, 90)
				}
				return result
			}
			status := normalizePollStatus(data)
			if onProgress != nil {
				onProgress(result, pollProgress(data, 50))
			}
			if status == "failed" {
				result.Message = "图片生成失败: " + raw
				return result
			}
		}
		time.Sleep(5 * time.Second)
	}
	result.Message = fmt.Sprintf("图片任务%s仍未完成，已等待%d秒", taskID, timeout)
	return result
}

func (s *ChannelService) pollVideoTask(apiURL, apiKey string, firstResp map[string]interface{}, timeout int, onProgress func(*TestResult, int)) *TestResult {
	result := &TestResult{Success: false, OutputType: "video"}
	taskID := extractTaskID(firstResp)
	if taskID == "" {
		result.Message = "视频任务已提交，但响应中没有任务ID"
		return result
	}
	if timeout <= 0 {
		timeout = 600
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	client := &http.Client{Timeout: 30 * time.Second}
	paths := asyncTaskPollPaths(apiURL, taskID, "videos")
	for time.Now().Before(deadline) {
		for _, url := range paths {
			data, raw, ok := pollJSON(client, apiKey, url)
			if raw != "" {
				result.RawResponse += raw + "\n"
			}
			if !ok {
				continue
			}
			applyUsage(data, result)
			result.Videos = extractVideoGenerationURLs(data)
			result.VideoCount = int64(len(result.Videos))
			if result.VideoCount > 0 {
				result.Success = true
				result.Message = "视频生成成功"
				if onProgress != nil {
					onProgress(result, 90)
				}
				return result
			}
			if onProgress != nil {
				onProgress(result, pollProgress(data, 50))
			}
			status := normalizePollStatus(data)
			if status == "failed" {
				result.Message = "视频生成失败: " + raw
				return result
			}
		}
		time.Sleep(5 * time.Second)
	}
	result.Message = fmt.Sprintf("视频任务%s仍未完成，已等待%d秒", taskID, timeout)
	return result
}

func pollJSON(client *http.Client, apiKey, url string) (map[string]interface{}, string, bool) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", false
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, requestErrorMessage(err, 30), false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var data map[string]interface{}
	if json.Unmarshal(body, &data) != nil {
		return nil, string(body), false
	}
	return data, string(body), resp.StatusCode >= 200 && resp.StatusCode < 300
}

func asyncTaskPollPaths(apiURL, taskID, mediaPath string) []string {
	base := strings.TrimRight(apiURL, "/")
	return []string{
		fmt.Sprintf("%s/%s/generations/%s", base, mediaPath, taskID),
		fmt.Sprintf("%s/%s/tasks/%s", base, mediaPath, taskID),
		fmt.Sprintf("%s/%s/%s", base, mediaPath, taskID),
		fmt.Sprintf("%s/%s", base, taskID),
		fmt.Sprintf("%s/tasks/%s", base, taskID),
		fmt.Sprintf("%s/task/%s", base, taskID),
		fmt.Sprintf("%s/jobs/%s", base, taskID),
		fmt.Sprintf("%s/job/%s", base, taskID),
		fmt.Sprintf("%s/predictions/%s", base, taskID),
		fmt.Sprintf("%s/requests/%s", base, taskID),
	}
}

func asyncImagePending(resp map[string]interface{}) bool {
	status := normalizePollStatus(resp)
	return extractTaskID(resp) != "" && (status == "" || status == "queued" || status == "running" || status == "submitted")
}

func asyncVideoPending(resp map[string]interface{}) bool {
	status := normalizePollStatus(resp)
	return extractTaskID(resp) != "" && (status == "" || status == "queued" || status == "running" || status == "submitted")
}

func normalizePollStatus(data map[string]interface{}) string {
	for _, key := range []string{"status", "state", "task_status", "taskStatus", "prediction_status"} {
		s := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", data[key])))
		switch s {
		case "success", "succeeded", "complete", "completed", "done", "finished", "ready":
			return "succeeded"
		case "fail", "failed", "error", "cancelled", "canceled":
			return "failed"
		case "queued", "queue", "pending", "waiting", "starting", "submitted":
			return "queued"
		case "running", "processing", "generating", "in_progress", "in-progress":
			return "running"
		}
	}
	for _, v := range data {
		if child, ok := v.(map[string]interface{}); ok {
			if s := normalizePollStatus(child); s != "" {
				return s
			}
		}
	}
	return ""
}

func pollProgress(data map[string]interface{}, fallback int) int {
	if progress := findProgressValue(data); progress > 0 {
		return progress
	}
	return fallback
}

func findProgressValue(v interface{}) int {
	switch x := v.(type) {
	case map[string]interface{}:
		for _, key := range []string{"progress", "percentage", "percent", "percent_complete", "progress_percent"} {
			if p := normalizeProgressValue(x[key]); p > 0 {
				return p
			}
		}
		for _, child := range x {
			if p := findProgressValue(child); p > 0 {
				return p
			}
		}
	case []interface{}:
		for _, child := range x {
			if p := findProgressValue(child); p > 0 {
				return p
			}
		}
	}
	return 0
}

func normalizeProgressValue(v interface{}) int {
	switch n := v.(type) {
	case float64:
		if n > 0 && n <= 1 {
			return int(n * 100)
		}
		if n > 0 && n <= 100 {
			return int(n)
		}
	case int:
		if n > 0 && n <= 100 {
			return n
		}
	case string:
		s := strings.TrimSpace(strings.TrimSuffix(n, "%"))
		var f float64
		if _, err := fmt.Sscanf(s, "%f", &f); err == nil {
			if f > 0 && f <= 1 {
				return int(f * 100)
			}
			if f > 0 && f <= 100 {
				return int(f)
			}
		}
	}
	return 0
}

func extractTaskID(resp map[string]interface{}) string {
	for _, key := range []string{"id", "task_id", "taskId", "video_id", "image_id", "job_id", "jobId", "request_id", "requestId", "prediction_id", "predictionId"} {
		if v, ok := resp[key].(string); ok && v != "" {
			return v
		}
	}
	if data, ok := resp["data"].(map[string]interface{}); ok {
		return extractTaskID(data)
	}
	return ""
}

func requestErrorMessage(err error, timeout int) string {
	msg := err.Error()
	if strings.Contains(msg, "Client.Timeout") || strings.Contains(msg, "context deadline exceeded") {
		return fmt.Sprintf("上游模型生成超时，已等待%d秒仍未返回结果，请调大渠道超时或稍后重试。原始错误: %v", timeout, err)
	}
	return fmt.Sprintf("请求失败: %v", err)
}

func applyUsage(resp map[string]interface{}, result *TestResult) {
	usage, ok := resp["usage"].(map[string]interface{})
	if !ok {
		return
	}
	input := usageInt(usage, "prompt_tokens", "input_tokens")
	output := usageInt(usage, "completion_tokens", "output_tokens")
	cache := usageInt(usage, "prompt_cache_hit_tokens", "cached_tokens", "cache_tokens")
	if details, ok := usage["prompt_tokens_details"].(map[string]interface{}); ok {
		if v := usageInt(details, "cached_tokens", "cache_read_input_tokens"); v > cache {
			cache = v
		}
	}
	if details, ok := usage["input_tokens_details"].(map[string]interface{}); ok {
		if v := usageInt(details, "cached_tokens", "cache_read_input_tokens"); v > cache {
			cache = v
		}
	}
	if input < cache {
		input = cache
	}
	result.CacheTokens = cache
	result.InputTokens = input - cache
	result.OutputTokens = output
}

func usageInt(m map[string]interface{}, keys ...string) int64 {
	for _, key := range keys {
		if v, ok := numberToInt64(m[key]); ok {
			return v
		}
	}
	return 0
}

func numberToInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}

func extractImagesFromResponse(resp map[string]interface{}) []string {
	images := make([]string, 0)
	if data, ok := resp["data"].([]interface{}); ok {
		for _, item := range data {
			if m, ok := item.(map[string]interface{}); ok {
				if url, ok := m["url"].(string); ok && url != "" {
					images = append(images, url)
				} else if b64, ok := m["b64_json"].(string); ok && b64 != "" {
					images = append(images, "data:image/png;base64,"+b64)
				}
			}
		}
	}
	if choices, ok := resp["choices"].([]interface{}); ok {
		for _, choice := range choices {
			choiceMap, ok := choice.(map[string]interface{})
			if !ok {
				continue
			}
			msg, _ := choiceMap["message"].(map[string]interface{})
			content, ok := msg["content"].([]interface{})
			if !ok {
				continue
			}
			for _, part := range content {
				partMap, ok := part.(map[string]interface{})
				if !ok {
					continue
				}
				if imageURL, ok := partMap["image_url"].(map[string]interface{}); ok {
					if url, ok := imageURL["url"].(string); ok && url != "" {
						images = append(images, url)
					}
				} else if url, ok := partMap["url"].(string); ok && url != "" {
					images = append(images, url)
				}
			}
		}
	}
	return uniqueStrings(append(images, collectMediaURLs(resp, "image")...))
}

func extractVideosFromResponse(resp map[string]interface{}) []string {
	videos := make([]string, 0)
	if data, ok := resp["data"].([]interface{}); ok {
		for _, item := range data {
			if m, ok := item.(map[string]interface{}); ok {
				if url, ok := m["video_url"].(string); ok && url != "" {
					videos = append(videos, url)
				} else if url, ok := m["url"].(string); ok && url != "" {
					if typ, _ := m["type"].(string); typ == "video" {
						videos = append(videos, url)
					}
				}
			}
		}
	}
	return uniqueStrings(append(videos, collectMediaURLs(resp, "video")...))
}

func extractVideoGenerationURLs(resp map[string]interface{}) []string {
	videos := extractVideosFromResponse(resp)
	if len(videos) > 0 {
		return videos
	}
	if data, ok := resp["data"].([]interface{}); ok {
		for _, item := range data {
			if m, ok := item.(map[string]interface{}); ok {
				if url, ok := m["url"].(string); ok && url != "" {
					videos = append(videos, url)
				}
			}
		}
	}
	return uniqueStrings(append(videos, collectMediaURLs(resp, "video")...))
}

func countImagesInResponse(resp map[string]interface{}) int64 {
	count := int64(0)
	if data, ok := resp["data"].([]interface{}); ok {
		for _, item := range data {
			if m, ok := item.(map[string]interface{}); ok {
				if _, ok := m["url"].(string); ok {
					count++
				} else if _, ok := m["b64_json"].(string); ok {
					count++
				}
			}
		}
	}
	if choices, ok := resp["choices"].([]interface{}); ok {
		for _, choice := range choices {
			choiceMap, ok := choice.(map[string]interface{})
			if !ok {
				continue
			}
			msg, _ := choiceMap["message"].(map[string]interface{})
			content, ok := msg["content"].([]interface{})
			if !ok {
				continue
			}
			for _, part := range content {
				partMap, ok := part.(map[string]interface{})
				if !ok {
					continue
				}
				t, _ := partMap["type"].(string)
				if t == "image_url" || t == "output_image" || t == "image" {
					count++
				}
			}
		}
	}
	if urls := collectMediaURLs(resp, "image"); int64(len(urls)) > count {
		return int64(len(urls))
	}
	return count
}

func countVideosInResponse(resp map[string]interface{}) int64 {
	count := int64(0)
	if data, ok := resp["data"].([]interface{}); ok {
		for _, item := range data {
			if m, ok := item.(map[string]interface{}); ok {
				if _, ok := m["video_url"].(string); ok {
					count++
				} else if _, ok := m["url"].(string); ok {
					if typ, _ := m["type"].(string); typ == "video" {
						count++
					}
				}
			}
		}
	}
	if urls := collectMediaURLs(resp, "video"); int64(len(urls)) > count {
		return int64(len(urls))
	}
	return count
}

func collectMediaURLs(v interface{}, kind string) []string {
	urls := make([]string, 0)
	collectMediaURLsInto(v, kind, "", &urls)
	return uniqueStrings(urls)
}

func collectMediaURLsInto(v interface{}, kind, parentKey string, out *[]string) {
	switch x := v.(type) {
	case map[string]interface{}:
		for k, val := range x {
			collectMediaURLsInto(val, kind, strings.ToLower(k), out)
		}
	case []interface{}:
		for _, item := range x {
			collectMediaURLsInto(item, kind, parentKey, out)
		}
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return
		}
		if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
			var nested interface{}
			if json.Unmarshal([]byte(s), &nested) == nil {
				collectMediaURLsInto(nested, kind, parentKey, out)
				return
			}
		}
		if kind == "image" && isImageValue(s, parentKey) {
			*out = append(*out, normalizeMediaURL(s, "image"))
		}
		if kind == "video" && isVideoValue(s, parentKey) {
			*out = append(*out, s)
		}
	}
}

func isImageValue(s, key string) bool {
	ls := strings.ToLower(s)
	lk := strings.ToLower(key)
	if strings.HasPrefix(ls, "data:image/") {
		return true
	}
	if strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "https://") {
		return strings.Contains(lk, "image") || strings.Contains(lk, "img") || strings.Contains(ls, ".png") || strings.Contains(ls, ".jpg") || strings.Contains(ls, ".jpeg") || strings.Contains(ls, ".webp") || strings.Contains(ls, ".gif")
	}
	return (strings.Contains(lk, "b64") || strings.Contains(lk, "base64")) && len(s) > 80
}

func isVideoValue(s, key string) bool {
	ls := strings.ToLower(s)
	lk := strings.ToLower(key)
	if !(strings.HasPrefix(ls, "http://") || strings.HasPrefix(ls, "https://")) {
		return false
	}
	return strings.Contains(lk, "video") || strings.Contains(lk, "url") || strings.Contains(lk, "file") || strings.Contains(ls, ".mp4") || strings.Contains(ls, ".webm") || strings.Contains(ls, ".mov") || strings.Contains(ls, ".m3u8")
}

func normalizeMediaURL(s, kind string) string {
	if strings.HasPrefix(strings.ToLower(s), "data:") || strings.HasPrefix(strings.ToLower(s), "http") {
		return s
	}
	if kind == "image" {
		return "data:image/png;base64," + s
	}
	return s
}

func uniqueStrings(items []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}
