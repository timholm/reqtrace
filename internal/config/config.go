package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds all runtime configuration for reqtrace.
type Config struct {
	DataDir string `json:"data_dir"`
	LLM     LLMConfig `json:"llm"`
	API     APIConfig `json:"api"`
}

// LLMConfig controls model routing and provider credentials.
type LLMConfig struct {
	DefaultProvider string            `json:"default_provider"` // openai, anthropic, ollama
	OllamaURL       string            `json:"ollama_url"`
	OpenAIKey       string            `json:"openai_api_key"`
	AnthropicKey    string            `json:"anthropic_api_key"`
	MaxCostPerQuery float64           `json:"max_cost_per_query_usd"`
	ModelOverrides  map[string]string `json:"model_overrides"`
}

// APIConfig controls the embedded HTTP server.
type APIConfig struct {
	Addr string `json:"addr"`
}

// Default returns sensible defaults.
func Default() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		DataDir: filepath.Join(home, ".reqtrace"),
		LLM: LLMConfig{
			DefaultProvider: "ollama",
			OllamaURL:       "http://localhost:11434",
			MaxCostPerQuery: 0.10,
			ModelOverrides:  map[string]string{},
		},
		API: APIConfig{
			Addr: "127.0.0.1:8765",
		},
	}
}

// Load reads a config file and merges with defaults. The path may be empty.
func Load(path string) (*Config, error) {
	cfg := Default()
	if path == "" {
		path = defaultConfigPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	// Env overrides
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.LLM.OpenAIKey = v
	}
	if v := os.Getenv("ANTHROPIC_API_KEY"); v != "" {
		cfg.LLM.AnthropicKey = v
	}
	if v := os.Getenv("REQTRACE_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	return cfg, nil
}

// Save writes the config to disk.
func Save(cfg *Config, path string) error {
	if path == "" {
		path = defaultConfigPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".reqtrace", "config.json")
}
