package config

import (
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.LLM.DefaultProvider != "ollama" {
		t.Errorf("expected ollama, got %s", cfg.LLM.DefaultProvider)
	}
	if cfg.LLM.OllamaURL != "http://localhost:11434" {
		t.Errorf("unexpected OllamaURL: %s", cfg.LLM.OllamaURL)
	}
	if cfg.LLM.MaxCostPerQuery != 0.10 {
		t.Errorf("expected 0.10, got %f", cfg.LLM.MaxCostPerQuery)
	}
	if cfg.API.Addr != "127.0.0.1:8765" {
		t.Errorf("unexpected API addr: %s", cfg.API.Addr)
	}
	if cfg.LLM.ModelOverrides == nil {
		t.Error("ModelOverrides should be initialized")
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(filepath.Join(dir, "nonexistent.json"))
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
	if cfg.LLM.DefaultProvider != "ollama" {
		t.Errorf("expected default provider ollama, got %s", cfg.LLM.DefaultProvider)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	cfg := Default()
	cfg.LLM.OpenAIKey = "test-openai-key"
	cfg.API.Addr = "0.0.0.0:9090"

	if err := Save(cfg, path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.LLM.OpenAIKey != "test-openai-key" {
		t.Errorf("expected test-openai-key, got %s", loaded.LLM.OpenAIKey)
	}
	if loaded.API.Addr != "0.0.0.0:9090" {
		t.Errorf("expected 0.0.0.0:9090, got %s", loaded.API.Addr)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	// Write a config file so env-var override code is reached.
	if err := Save(Default(), path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	t.Setenv("OPENAI_API_KEY", "env-openai")
	t.Setenv("ANTHROPIC_API_KEY", "env-anthropic")
	t.Setenv("REQTRACE_DATA_DIR", dir+"/data")

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.LLM.OpenAIKey != "env-openai" {
		t.Errorf("expected env-openai, got %s", loaded.LLM.OpenAIKey)
	}
	if loaded.LLM.AnthropicKey != "env-anthropic" {
		t.Errorf("expected env-anthropic, got %s", loaded.LLM.AnthropicKey)
	}
	if loaded.DataDir != dir+"/data" {
		t.Errorf("expected data dir override, got %s", loaded.DataDir)
	}
}

func TestSaveCreatesParentDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "subdir", "config.json")

	if err := Save(Default(), path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load after nested save failed: %v", err)
	}
	if loaded.LLM.DefaultProvider != "ollama" {
		t.Errorf("unexpected provider: %s", loaded.LLM.DefaultProvider)
	}
}
