// Package store provides a simple JSON-file-backed persistent store for all
// reqtrace entities: documents, chunks, requirements, traces and gaps.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ---- Domain types ----------------------------------------------------------

// Document represents an ingested source file.
type Document struct {
	ID        string    `json:"id"`
	Path      string    `json:"path"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // pdf, docx, txt, csv
	Hash      string    `json:"hash"` // SHA-256 of file content
	IngestedAt time.Time `json:"ingested_at"`
	Version   int       `json:"version"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Chunk is a text segment extracted from a document.
type Chunk struct {
	ID         string  `json:"id"`
	DocumentID string  `json:"document_id"`
	Index      int     `json:"index"`
	Text       string  `json:"text"`
	PageNum    int     `json:"page_num,omitempty"`
	TFScores   map[string]float64 `json:"tf_scores,omitempty"` // term frequencies for BM25
}

// Requirement is an extracted requirement statement.
type Requirement struct {
	ID          string            `json:"id"`
	DocumentID  string            `json:"document_id"`
	ChunkID     string            `json:"chunk_id"`
	Text        string            `json:"text"`
	Type        string            `json:"type"`       // functional, performance, safety, security, interface
	Priority    string            `json:"priority"`   // shall, should, may
	Status      string            `json:"status"`     // active, deprecated, changed
	Tags        []string          `json:"tags"`
	ExtractedAt time.Time         `json:"extracted_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Trace links two requirements as related.
type Trace struct {
	ID          string    `json:"id"`
	SourceID    string    `json:"source_id"`
	TargetID    string    `json:"target_id"`
	Type        string    `json:"type"`       // satisfies, refines, conflicts, derived_from
	Confidence  float64   `json:"confidence"` // 0-1
	CreatedAt   time.Time `json:"created_at"`
	Method      string    `json:"method"` // manual, auto-semantic, auto-lexical
}

// ComplianceGap records a missing or partial coverage of a standard clause.
type ComplianceGap struct {
	ID         string    `json:"id"`
	Standard   string    `json:"standard"`
	Clause     string    `json:"clause"`
	Severity   string    `json:"severity"` // critical, major, minor
	Status     string    `json:"status"`   // open, addressed
	DocumentID string    `json:"document_id,omitempty"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
}

// SupplierRisk captures a risk score for a supplier document.
type SupplierRisk struct {
	ID           string    `json:"id"`
	SupplierName string    `json:"supplier_name"`
	DocumentID   string    `json:"document_id"`
	Score        float64   `json:"score"` // 0-100, higher = riskier
	Factors      map[string]float64 `json:"factors"`
	AssessedAt   time.Time `json:"assessed_at"`
}

// ---- Store -----------------------------------------------------------------

// Store is the single source of truth backed by JSON files.
type Store struct {
	mu          sync.RWMutex
	dir         string
	Documents   map[string]*Document    `json:"documents"`
	Chunks      map[string]*Chunk       `json:"chunks"`
	Requirements map[string]*Requirement `json:"requirements"`
	Traces      map[string]*Trace       `json:"traces"`
	Gaps        map[string]*ComplianceGap `json:"gaps"`
	Risks       map[string]*SupplierRisk  `json:"risks"`
}

// Open loads (or creates) a store at dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	s := &Store{
		dir:          dir,
		Documents:    make(map[string]*Document),
		Chunks:       make(map[string]*Chunk),
		Requirements: make(map[string]*Requirement),
		Traces:       make(map[string]*Trace),
		Gaps:         make(map[string]*ComplianceGap),
		Risks:        make(map[string]*SupplierRisk),
	}
	path := filepath.Join(dir, "store.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("decode store: %w", err)
	}
	return s, nil
}

// Save persists the store atomically.
func (s *Store) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, "store.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, "store.json"))
}

// ---- CRUD helpers ----------------------------------------------------------

func (s *Store) PutDocument(d *Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Documents[d.ID] = d
	return s.saveLocked()
}

func (s *Store) GetDocument(id string) (*Document, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.Documents[id]
	return d, ok
}

func (s *Store) ListDocuments() []*Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Document, 0, len(s.Documents))
	for _, d := range s.Documents {
		out = append(out, d)
	}
	return out
}

func (s *Store) PutChunk(c *Chunk) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Chunks[c.ID] = c
	return s.saveLocked()
}

func (s *Store) ChunksByDocument(docID string) []*Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Chunk
	for _, c := range s.Chunks {
		if c.DocumentID == docID {
			out = append(out, c)
		}
	}
	return out
}

func (s *Store) AllChunks() []*Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Chunk, 0, len(s.Chunks))
	for _, c := range s.Chunks {
		out = append(out, c)
	}
	return out
}

func (s *Store) PutRequirement(r *Requirement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Requirements[r.ID] = r
	return s.saveLocked()
}

func (s *Store) GetRequirement(id string) (*Requirement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.Requirements[id]
	return r, ok
}

func (s *Store) RequirementsByDocument(docID string) []*Requirement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Requirement
	for _, r := range s.Requirements {
		if r.DocumentID == docID {
			out = append(out, r)
		}
	}
	return out
}

func (s *Store) AllRequirements() []*Requirement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Requirement, 0, len(s.Requirements))
	for _, r := range s.Requirements {
		out = append(out, r)
	}
	return out
}

func (s *Store) PutTrace(t *Trace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Traces[t.ID] = t
	return s.saveLocked()
}

func (s *Store) TracesFrom(reqID string) []*Trace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Trace
	for _, t := range s.Traces {
		if t.SourceID == reqID {
			out = append(out, t)
		}
	}
	return out
}

func (s *Store) AllTraces() []*Trace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Trace, 0, len(s.Traces))
	for _, t := range s.Traces {
		out = append(out, t)
	}
	return out
}

func (s *Store) PutGap(g *ComplianceGap) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Gaps[g.ID] = g
	return s.saveLocked()
}

func (s *Store) AllGaps() []*ComplianceGap {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*ComplianceGap, 0, len(s.Gaps))
	for _, g := range s.Gaps {
		out = append(out, g)
	}
	return out
}

func (s *Store) PutRisk(r *SupplierRisk) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Risks[r.ID] = r
	return s.saveLocked()
}

func (s *Store) AllRisks() []*SupplierRisk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*SupplierRisk, 0, len(s.Risks))
	for _, r := range s.Risks {
		out = append(out, r)
	}
	return out
}

// DeleteDocument removes a document and all associated chunks and requirements.
func (s *Store) DeleteDocument(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Documents, id)
	for cid, c := range s.Chunks {
		if c.DocumentID == id {
			delete(s.Chunks, cid)
		}
	}
	for rid, r := range s.Requirements {
		if r.DocumentID == id {
			delete(s.Requirements, rid)
		}
	}
	return s.saveLocked()
}

func (s *Store) Stats() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]int{
		"documents":    len(s.Documents),
		"chunks":       len(s.Chunks),
		"requirements": len(s.Requirements),
		"traces":       len(s.Traces),
		"gaps":         len(s.Gaps),
		"risks":        len(s.Risks),
	}
}
