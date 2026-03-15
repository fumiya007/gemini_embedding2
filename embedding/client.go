package embedding

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	apiEndpoint = "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2-preview:embedContent"
	maxRetries  = 3
	retryDelay  = time.Second
)

type EmbeddingRequest struct {
	Model   string  `json:"model"`
	Content Content `json:"content"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text       string      `json:"text,omitempty"`
	InlineData *InlineData `json:"inline_data,omitempty"`
}

type InlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

type EmbeddingResponse struct {
	Embedding Embedding `json:"embedding"`
}

type Embedding struct {
	Values []float64 `json:"values"`
}

func GetTextEmbedding(apiKey, text string) ([]float64, error) {
	req := EmbeddingRequest{
		Model: "models/gemini-embedding-2-preview",
		Content: Content{
			Parts: []Part{
				{Text: text},
			},
		},
	}

	return callAPI(apiKey, req)
}

func GetBatchEmbeddings(apiKey string, texts []string) ([][]float64, error) {
	embeddings := make([][]float64, 0, len(texts))
	
	for i, text := range texts {
		embedding, err := GetTextEmbedding(apiKey, text)
		if err != nil {
			return nil, fmt.Errorf("failed to get embedding for text %d: %w", i, err)
		}
		embeddings = append(embeddings, embedding)
		
		if i < len(texts)-1 {
			time.Sleep(retryDelay)
		}
	}
	
	return embeddings, nil
}

func GetImageEmbedding(apiKey, imagePath string) ([]float64, error) {
	data, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read image file: %w", err)
	}
	
	mimeType := "image/jpeg"
	if bytes.HasPrefix(data, []byte("\x89PNG")) {
		mimeType = "image/png"
	}
	
	encodedData := base64.StdEncoding.EncodeToString(data)
	
	req := EmbeddingRequest{
		Model: "models/gemini-embedding-2-preview",
		Content: Content{
			Parts: []Part{
				{
					InlineData: &InlineData{
						MimeType: mimeType,
						Data:     encodedData,
					},
				},
			},
		},
	}
	
	return callAPI(apiKey, req)
}

func GetVideoEmbedding(apiKey, videoPath string) ([]float64, error) {
	data, err := os.ReadFile(videoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read video file: %w", err)
	}
	
	// Check file size (20MB limit for inline data)
	if len(data) > 20*1024*1024 {
		return nil, fmt.Errorf("video file is too large (>20MB). Please use a smaller file or the Files API")
	}
	
	mimeType := "video/mp4"
	// Check for MOV format (QuickTime signature)
	if len(data) > 8 && bytes.Contains(data[4:12], []byte("ftyp")) {
		if bytes.Contains(data[8:16], []byte("qt")) {
			mimeType = "video/quicktime"
		}
	}
	
	encodedData := base64.StdEncoding.EncodeToString(data)
	
	req := EmbeddingRequest{
		Model: "models/gemini-embedding-2-preview",
		Content: Content{
			Parts: []Part{
				{
					InlineData: &InlineData{
						MimeType: mimeType,
						Data:     encodedData,
					},
				},
			},
		},
	}
	
	return callAPI(apiKey, req)
}

func callAPI(apiKey string, req EmbeddingRequest) ([]float64, error) {
	url := fmt.Sprintf("%s?key=%s", apiEndpoint, apiKey)
	
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("network error: %w", err)
			time.Sleep(retryDelay)
			continue
		}
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = fmt.Errorf("failed to read response: %w", err)
			time.Sleep(retryDelay)
			continue
		}
		
		if resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("rate limited (429)")
			time.Sleep(retryDelay)
			continue
		}
		
		if resp.StatusCode == http.StatusBadRequest {
			return nil, fmt.Errorf("bad request (400): %s", string(body))
		}
		
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
		}
		
		var embResp EmbeddingResponse
		if err := json.Unmarshal(body, &embResp); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}
		
		return embResp.Embedding.Values, nil
	}
	
	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}