# reqtrace

## Overview

ReqTrace is a Go library and binary for requirement traceability and compliance gap detection in manufacturing and regulated-industry engineering workflows. It ingests industrial documents, extracts requirements using multi-provider LLM orchestration, links requirements across documents in a persistent traceability graph, and scores supplier risk and compliance gaps. It is aimed at requirements engineering and quality/compliance teams at automotive OEMs, aerospace firms, and Tier-1 suppliers.

## Quick Start

```
make build
make test
./bin/reqtrace --help
```

## Key Files

| File | Description |
|---|---|
| `Makefile` | Build (`make build`) and test (`make test`) targets |
| `go.mod` | Module `github.com/timholm/reqtrace`, Go 1.22 |
| `internal/config/config.go` | Config struct, `Load`/`Save`/`Default` — reads `~/.reqtrace/config.json` and env vars |
| `internal/store/store.go` | Thread-safe JSON-file store for all domain entities; atomic saves via temp-file rename |
| `internal/llm/provider.go` | `Provider` interface; OpenAI, Anthropic, Ollama, and MockProvider implementations |
| `internal/llm/router.go` | `Router` — maps task types to cost profiles, selects cheapest adequate provider |

## How to Extend

**New domain entity** (e.g. `AuditEvent`):
1. Add struct with JSON tags to `internal/store/store.go`
2. Add `map[string]*AuditEvent` field to `Store`, initialise in `Open`
3. Add `Put`, `Get`, `All` methods following existing CRUD patterns
4. Add the count to `Stats()`

**New LLM provider** (e.g. Gemini):
1. Add a struct implementing the `Provider` interface in `internal/llm/provider.go`
2. Add constructor `NewGemini(apiKey, model string) Provider`
3. Register in `NewRouter` in `internal/llm/router.go` when the relevant config key is set

**New task profile**:
1. Add an entry to `defaultProfiles` in `internal/llm/router.go`
2. Set `PreferLocal: true` for cheap/simple tasks, `false` for tasks needing stronger models

**New CLI command**:
1. Create `cmd/<name>.go` with a cobra `Command`
2. Wire it to the root command in `cmd/root.go`
3. Load config with `config.Load(cfgPath)`, open store with `store.Open(cfg.DataDir)`

## Testing

Run all tests:
```
make test
```

Adding tests:
- Use `store.Open(t.TempDir())` to get an isolated store per test — no shared state.
- Use `&llm.MockProvider{Response: "..."}` to avoid real LLM calls; inject it directly or set it as the sole provider in a `Router`.
- Config tests: call `config.Default()` directly or write a temp JSON file and pass its path to `config.Load`.
- Table-driven tests are the standard pattern in this codebase.
