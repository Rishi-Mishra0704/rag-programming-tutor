package logic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ollamaResponse struct {
	Embedding []float64 `json:"embedding"`
}

type OllamaClient struct {
	baseURL string
	model   string
}

func NewOllamaClient() *OllamaClient {
	return &OllamaClient{
		baseURL: "http://localhost:11434",
		model:   "nomic-embed-text",
	}
}

func (o *OllamaClient) embed(text string) ([]float32, error) {
	body, err := json.Marshal(ollamaRequest{
		Model:  o.model,
		Prompt: text,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := http.Post(o.baseURL+"/api/embeddings", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama api call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama api returned status %d", resp.StatusCode)
	}

	var result ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if len(result.Embedding) == 0 {
		return nil, fmt.Errorf("ollama returned no embeddings")
	}

	// convert float64 -> float32
	out := make([]float32, len(result.Embedding))
	for i, v := range result.Embedding {
		out[i] = float32(v)
	}
	return out, nil
}

func (o *OllamaClient) EmbedDocument(text string) ([]float32, error) {
	return o.embed(text)
}

func (o *OllamaClient) EmbedQuery(text string) ([]float32, error) {
	return o.embed(text)
}
