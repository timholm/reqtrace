// Package llm provides a unified interface for interacting with multiple LLM
// providers (OpenAI, Anthropic, Ollama) and a cost-aware router.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Message is a single turn in a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request encapsulates an LLM inference request.
type Request struct {
	Messages    []Message
	System      string
	MaxTokens   int
	Temperature float64
	// Hint for routing — e.g. "extraction", "classification", "summary"
	Task string
}

// Response holds the raw model output.
type Response struct {
	Content      string
	Model        string
	InputTokens  int
	OutputTokens int
	Cost         float64 // estimated USD
}

// Provider is the interface all LLM backends implement.
type Provider interface {
	Name() string
	Complete(ctx context.Context, req Request) (*Response, error)
	// EstimateCost returns estimated USD for the given token counts.
	EstimateCost(inputTokens, outputTokens int) float64
}

// ---- OpenAI ----------------------------------------------------------------

type openAIProvider struct {
	apiKey  string
	baseURL string
	model   string
}

// NewOpenAI creates an OpenAI provider.
func NewOpenAI(apiKey, model string) Provider {
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &openAIProvider{apiKey: apiKey, baseURL: "https://api.openai.com", model: model}
}

func (p *openAIProvider) Name() string { return "openai/" + p.model }

func (p *openAIProvider) EstimateCost(in, out int) float64 {
	// gpt-4o-mini: $0.15/1M input, $0.60/1M output
	return float64(in)*0.15/1_000_000 + float64(out)*0.60/1_000_000
}

func (p *openAIProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	msgs := make([]map[string]string, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	maxTok := req.MaxTokens
	if maxTok == 0 {
		maxTok = 2048
	}
	body := map[string]any{
		"model":       p.model,
		"messages":    msgs,
		"max_tokens":  maxTok,
		"temperature": req.Temperature,
	}
	data, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		p.baseURL+"/v1/chat/completions", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("openai %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("openai: no choices returned")
	}
	inTok := out.Usage.PromptTokens
	outTok := out.Usage.CompletionTokens
	return &Response{
		Content:      out.Choices[0].Message.Content,
		Model:        p.model,
		InputTokens:  inTok,
		OutputTokens: outTok,
		Cost:         p.EstimateCost(inTok, outTok),
	}, nil
}

// ---- Anthropic -------------------------------------------------------------

type anthropicProvider struct {
	apiKey string
	model  string
}

// NewAnthropic creates an Anthropic provider.
func NewAnthropic(apiKey, model string) Provider {
	if model == "" {
		model = "claude-haiku-4-5-20251001"
	}
	return &anthropicProvider{apiKey: apiKey, model: model}
}

func (p *anthropicProvider) Name() string { return "anthropic/" + p.model }

func (p *anthropicProvider) EstimateCost(in, out int) float64 {
	// claude-haiku: $0.80/1M input, $4.00/1M output
	return float64(in)*0.80/1_000_000 + float64(out)*4.00/1_000_000
}

func (p *anthropicProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	msgs := make([]map[string]string, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	maxTok := req.MaxTokens
	if maxTok == 0 {
		maxTok = 2048
	}
	body := map[string]any{
		"model":      p.model,
		"max_tokens": maxTok,
		"messages":   msgs,
	}
	if req.System != "" {
		body["system"] = req.System
	}
	data, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		"https://api.anthropic.com/v1/messages", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("anthropic %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if len(out.Content) == 0 {
		return nil, fmt.Errorf("anthropic: no content returned")
	}
	inTok := out.Usage.InputTokens
	outTok := out.Usage.OutputTokens
	return &Response{
		Content:      out.Content[0].Text,
		Model:        p.model,
		InputTokens:  inTok,
		OutputTokens: outTok,
		Cost:         p.EstimateCost(inTok, outTok),
	}, nil
}

// ---- Ollama (local) --------------------------------------------------------

type ollamaProvider struct {
	baseURL string
	model   string
}

// NewOllama creates an Ollama provider (local inference).
func NewOllama(baseURL, model string) Provider {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3.2"
	}
	return &ollamaProvider{baseURL: baseURL, model: model}
}

func (p *ollamaProvider) Name() string { return "ollama/" + p.model }

func (p *ollamaProvider) EstimateCost(_, _ int) float64 { return 0 } // free / local

func (p *ollamaProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	prompt := buildOllamaPrompt(req)
	body := map[string]any{
		"model":  p.model,
		"prompt": prompt,
		"stream": false,
		"options": map[string]any{
			"temperature": req.Temperature,
		},
	}
	if req.MaxTokens > 0 {
		body["options"].(map[string]any)["num_predict"] = req.MaxTokens
	}
	data, _ := json.Marshal(body)

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		p.baseURL+"/api/generate", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ollama %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		Response           string `json:"response"`
		PromptEvalCount    int    `json:"prompt_eval_count"`
		EvalCount          int    `json:"eval_count"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &Response{
		Content:      out.Response,
		Model:        p.model,
		InputTokens:  out.PromptEvalCount,
		OutputTokens: out.EvalCount,
		Cost:         0,
	}, nil
}

func buildOllamaPrompt(req Request) string {
	var sb strings.Builder
	if req.System != "" {
		sb.WriteString("System: ")
		sb.WriteString(req.System)
		sb.WriteString("\n\n")
	}
	for _, m := range req.Messages {
		switch m.Role {
		case "user":
			sb.WriteString("User: ")
		case "assistant":
			sb.WriteString("Assistant: ")
		}
		sb.WriteString(m.Content)
		sb.WriteString("\n")
	}
	sb.WriteString("Assistant:")
	return sb.String()
}

// ---- Mock provider (for testing / offline use) -----------------------------

// MockProvider returns canned responses — used when no LLM keys are configured.
type MockProvider struct {
	Response string
}

func (p *MockProvider) Name() string { return "mock" }
func (p *MockProvider) EstimateCost(_, _ int) float64 { return 0 }
func (p *MockProvider) Complete(_ context.Context, req Request) (*Response, error) {
	text := p.Response
	if text == "" {
		text = fmt.Sprintf("[mock response for task=%s]", req.Task)
	}
	return &Response{Content: text, Model: "mock"}, nil
}
