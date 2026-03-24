package llm

import (
	"context"
	"strings"
	"testing"

	"github.com/timholm/reqtrace/internal/config"
)

func TestMockProviderCanned(t *testing.T) {
	p := &MockProvider{Response: "canned response"}

	if p.Name() != "mock" {
		t.Errorf("expected mock, got %s", p.Name())
	}
	if p.EstimateCost(1000, 1000) != 0 {
		t.Error("mock cost should be 0")
	}

	resp, err := p.Complete(context.Background(), Request{Task: "extraction"})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if resp.Content != "canned response" {
		t.Errorf("expected canned response, got %s", resp.Content)
	}
	if resp.Model != "mock" {
		t.Errorf("expected model mock, got %s", resp.Model)
	}
}

func TestMockProviderDefaultResponse(t *testing.T) {
	p := &MockProvider{}
	resp, err := p.Complete(context.Background(), Request{Task: "classification"})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if resp.Content == "" {
		t.Error("expected non-empty default mock response")
	}
	if !strings.Contains(resp.Content, "classification") {
		t.Errorf("expected task name in default response, got: %s", resp.Content)
	}
}

func TestNewRouterNoCreds(t *testing.T) {
	cfg := config.Default()
	cfg.LLM.OllamaURL = "" // disable ollama so mock fallback triggers

	r := NewRouter(cfg)

	providers := r.Providers()
	if len(providers) != 1 {
		t.Fatalf("expected 1 provider (mock), got %d", len(providers))
	}
	if providers[0].Name() != "mock" {
		t.Errorf("expected mock provider, got %s", providers[0].Name())
	}
}

func TestNewRouterWithOllama(t *testing.T) {
	cfg := config.Default()
	// OllamaURL is set by default

	r := NewRouter(cfg)

	providers := r.Providers()
	if len(providers) != 1 {
		t.Fatalf("expected 1 provider (ollama), got %d", len(providers))
	}
	if !strings.HasPrefix(providers[0].Name(), "ollama/") {
		t.Errorf("expected ollama provider, got %s", providers[0].Name())
	}
}

func TestNewRouterCloudProviders(t *testing.T) {
	cfg := config.Default()
	cfg.LLM.OllamaURL = ""
	cfg.LLM.OpenAIKey = "sk-test"
	cfg.LLM.AnthropicKey = "ant-test"

	r := NewRouter(cfg)

	providers := r.Providers()
	if len(providers) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(providers))
	}
}

func TestRouterCompleteMock(t *testing.T) {
	cfg := config.Default()
	cfg.LLM.OllamaURL = ""

	r := NewRouter(cfg)
	resp, err := r.Complete(context.Background(), Request{Task: "extraction", Messages: []Message{{Role: "user", Content: "test"}}})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if resp.Model != "mock" {
		t.Errorf("expected mock model, got %s", resp.Model)
	}
}

func TestRouterUnknownTask(t *testing.T) {
	cfg := config.Default()
	cfg.LLM.OllamaURL = ""

	r := NewRouter(cfg)
	resp, err := r.Complete(context.Background(), Request{Task: "unknown_task"})
	if err != nil {
		t.Fatalf("unknown task should still succeed via mock: %v", err)
	}
	if resp == nil {
		t.Error("expected non-nil response")
	}
}

func TestBuildOllamaPrompt(t *testing.T) {
	req := Request{
		System: "You are a requirements analyst.",
		Messages: []Message{
			{Role: "user", Content: "Extract requirements."},
			{Role: "assistant", Content: "Sure."},
			{Role: "user", Content: "Please confirm."},
		},
	}

	prompt := buildOllamaPrompt(req)

	if !strings.Contains(prompt, "System: You are a requirements analyst.") {
		t.Errorf("expected system prompt, got: %s", prompt)
	}
	if !strings.Contains(prompt, "User: Extract requirements.") {
		t.Errorf("expected user message, got: %s", prompt)
	}
	if !strings.Contains(prompt, "Assistant: Sure.") {
		t.Errorf("expected assistant message, got: %s", prompt)
	}
	if !strings.HasSuffix(strings.TrimRight(prompt, " \t"), "Assistant:") {
		t.Errorf("expected prompt to end with 'Assistant:', got: %s", prompt)
	}
}

func TestBuildOllamaPromptNoSystem(t *testing.T) {
	req := Request{
		Messages: []Message{{Role: "user", Content: "Hello"}},
	}
	prompt := buildOllamaPrompt(req)
	if strings.Contains(prompt, "System:") {
		t.Error("should not include System: when system prompt is empty")
	}
}

func TestProviderCostEstimates(t *testing.T) {
	openai := NewOpenAI("key", "gpt-4o-mini")
	if openai.EstimateCost(1_000_000, 1_000_000) <= 0 {
		t.Error("OpenAI cost should be positive")
	}

	anthropic := NewAnthropic("key", "")
	if anthropic.EstimateCost(1_000_000, 1_000_000) <= 0 {
		t.Error("Anthropic cost should be positive")
	}

	ollama := NewOllama("", "")
	if ollama.EstimateCost(1_000_000, 1_000_000) != 0 {
		t.Error("Ollama cost should be 0 (local/free)")
	}
}

func TestProviderNames(t *testing.T) {
	tests := []struct {
		provider Provider
		prefix   string
	}{
		{NewOpenAI("key", "gpt-4o-mini"), "openai/"},
		{NewOpenAI("key", ""), "openai/"},
		{NewAnthropic("key", ""), "anthropic/"},
		{NewOllama("", ""), "ollama/"},
	}
	for _, tc := range tests {
		if !strings.HasPrefix(tc.provider.Name(), tc.prefix) {
			t.Errorf("expected name with prefix %s, got %s", tc.prefix, tc.provider.Name())
		}
	}
}
