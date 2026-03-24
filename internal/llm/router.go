package llm

import (
	"context"
	"fmt"

	"github.com/timholm/reqtrace/internal/config"
)

// TaskProfile maps task types to the cheapest adequate provider tier.
type TaskProfile struct {
	// PreferLocal means we try Ollama first (zero cost).
	PreferLocal bool
	// MaxCostUSD is the budget ceiling for a single call.
	MaxCostUSD float64
}

var defaultProfiles = map[string]TaskProfile{
	"classification": {PreferLocal: true, MaxCostUSD: 0.01},
	"extraction":     {PreferLocal: true, MaxCostUSD: 0.05},
	"summary":        {PreferLocal: true, MaxCostUSD: 0.05},
	"audit":          {PreferLocal: false, MaxCostUSD: 0.10},
	"gap_analysis":   {PreferLocal: false, MaxCostUSD: 0.10},
}

// Router selects the most cost-effective provider for each request.
type Router struct {
	cfg       *config.Config
	providers []Provider
}

// NewRouter builds a router from application config, constructing providers
// based on which credentials are available.
func NewRouter(cfg *config.Config) *Router {
	r := &Router{cfg: cfg}

	// Always add Ollama if configured (free / local).
	if cfg.LLM.OllamaURL != "" {
		model := cfg.LLM.ModelOverrides["ollama"]
		r.providers = append(r.providers, NewOllama(cfg.LLM.OllamaURL, model))
	}

	// Add cloud providers if keys are present.
	if cfg.LLM.OpenAIKey != "" {
		model := cfg.LLM.ModelOverrides["openai"]
		r.providers = append(r.providers, NewOpenAI(cfg.LLM.OpenAIKey, model))
	}
	if cfg.LLM.AnthropicKey != "" {
		model := cfg.LLM.ModelOverrides["anthropic"]
		r.providers = append(r.providers, NewAnthropic(cfg.LLM.AnthropicKey, model))
	}

	// Fallback mock when nothing is configured.
	if len(r.providers) == 0 {
		r.providers = append(r.providers, &MockProvider{})
	}

	return r
}

// Complete routes the request to the best available provider.
// It tries local first for cheap tasks, then falls through to cloud.
func (r *Router) Complete(ctx context.Context, req Request) (*Response, error) {
	profile, ok := defaultProfiles[req.Task]
	if !ok {
		profile = TaskProfile{PreferLocal: true, MaxCostUSD: r.cfg.LLM.MaxCostPerQuery}
	}

	ordered := r.orderedProviders(profile)
	var lastErr error
	for _, p := range ordered {
		resp, err := p.Complete(ctx, req)
		if err == nil {
			return resp, nil
		}
		lastErr = fmt.Errorf("provider %s: %w", p.Name(), err)
	}
	return nil, fmt.Errorf("all providers failed: %w", lastErr)
}

func (r *Router) orderedProviders(profile TaskProfile) []Provider {
	if !profile.PreferLocal {
		return r.providers
	}
	// Put Ollama (local) first.
	var local, remote []Provider
	for _, p := range r.providers {
		if _, ok := p.(*ollamaProvider); ok {
			local = append(local, p)
		} else {
			remote = append(remote, p)
		}
	}
	return append(local, remote...)
}

// Providers returns the list of configured providers for introspection.
func (r *Router) Providers() []Provider {
	return r.providers
}
