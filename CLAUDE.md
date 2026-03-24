# reqtrace

## Build & Test
- Build: make build
- Test: make test
- Language: Go

## Instructions
- Read SPEC.md for full requirements
- Implement all functionality described in SPEC.md
- Write real tests that pass
- Run make test before finishing

## Architecture

```
internal/
  config/     Config loading/saving (JSON file + env overrides). Entry point for all runtime settings.
  store/      Persistent JSON store for Document, Chunk, Requirement, Trace, ComplianceGap, SupplierRisk.
              Single file: ~/.reqtrace/store.json, written atomically via rename.
  llm/        LLM abstraction layer.
                provider.go — OpenAI, Anthropic, Ollama, MockProvider implementations
                router.go   — cost-aware Router; routes by task profile (extraction, audit, etc.)
```

Data flow: documents are ingested → split into Chunks → LLM extracts Requirements → Traces link requirements across documents → ComplianceGaps record missing standard coverage → SupplierRisks score vendor documents.

The Router always tries Ollama (free/local) first for cheap tasks (classification, extraction, summary), falling back to OpenAI or Anthropic for tasks requiring stronger models (audit, gap_analysis).

## Patterns

- **Error handling**: wrap with `fmt.Errorf("context: %w", err)`; return errors to callers, no panics in library code.
- **Concurrency**: Store uses `sync.RWMutex`; writes lock fully, reads use RLock. All public methods are safe for concurrent use.
- **Persistence**: Store writes are always atomic — marshal to tmp file, then `os.Rename`.
- **Config precedence**: env vars > config file values > `Default()` values.
- **Provider fallback**: Router tries providers in order and returns the first success; all-fail returns a wrapped error.
- **IDs**: domain entities use string IDs (caller-assigned UUIDs).
- **Tests**: use `MockProvider` for LLM calls; use `store.Open(t.TempDir())` for store tests.

## Common Tasks

- Add a new domain entity: add struct to `internal/store/store.go`, add CRUD methods following existing patterns, add field to `Store` struct and initialise in `Open`.
- Add a new LLM provider: implement the `Provider` interface in `internal/llm/provider.go`, register in `NewRouter` in `router.go`.
- Add a new task profile: add an entry to `defaultProfiles` in `internal/llm/router.go`.
- Add a CLI command: create `cmd/<command>.go` with a cobra `Command`, wire it in `cmd/root.go`.
- Fix a store bug: look in `internal/store/store.go`; check locking (RLock vs Lock) and the atomic save path.
- Run tests: make test
