package store

import (
	"testing"
	"time"
)

func TestOpenEmpty(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	stats := s.Stats()
	for k, v := range stats {
		if v != 0 {
			t.Errorf("expected empty store, key %s = %d", k, v)
		}
	}
}

func TestDocumentPutGet(t *testing.T) {
	s, _ := Open(t.TempDir())

	doc := &Document{
		ID:         "d1",
		Path:       "/tmp/spec.pdf",
		Name:       "spec.pdf",
		Type:       "pdf",
		IngestedAt: time.Now(),
	}
	if err := s.PutDocument(doc); err != nil {
		t.Fatalf("PutDocument: %v", err)
	}

	got, ok := s.GetDocument("d1")
	if !ok {
		t.Fatal("document not found")
	}
	if got.Name != "spec.pdf" {
		t.Errorf("expected spec.pdf, got %s", got.Name)
	}

	list := s.ListDocuments()
	if len(list) != 1 {
		t.Errorf("expected 1 document, got %d", len(list))
	}
}

func TestDocumentGetMissing(t *testing.T) {
	s, _ := Open(t.TempDir())
	_, ok := s.GetDocument("nonexistent")
	if ok {
		t.Error("expected false for missing document")
	}
}

func TestDeleteDocumentCascade(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutDocument(&Document{ID: "d1"})
	_ = s.PutChunk(&Chunk{ID: "c1", DocumentID: "d1"})
	_ = s.PutChunk(&Chunk{ID: "c2", DocumentID: "d1"})
	_ = s.PutRequirement(&Requirement{ID: "r1", DocumentID: "d1"})

	if err := s.DeleteDocument("d1"); err != nil {
		t.Fatalf("DeleteDocument: %v", err)
	}

	if _, ok := s.GetDocument("d1"); ok {
		t.Error("document should be deleted")
	}
	if len(s.ChunksByDocument("d1")) != 0 {
		t.Error("chunks should be deleted with document")
	}
	if len(s.RequirementsByDocument("d1")) != 0 {
		t.Error("requirements should be deleted with document")
	}
}

func TestChunks(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutChunk(&Chunk{ID: "c1", DocumentID: "doc1", Index: 0, Text: "first chunk"})
	_ = s.PutChunk(&Chunk{ID: "c2", DocumentID: "doc1", Index: 1, Text: "second chunk"})
	_ = s.PutChunk(&Chunk{ID: "c3", DocumentID: "doc2", Index: 0, Text: "other doc"})

	chunks := s.ChunksByDocument("doc1")
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks for doc1, got %d", len(chunks))
	}

	all := s.AllChunks()
	if len(all) != 3 {
		t.Errorf("expected 3 total chunks, got %d", len(all))
	}
}

func TestRequirements(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutRequirement(&Requirement{ID: "r1", DocumentID: "d1", Text: "shall work", Type: "functional"})
	_ = s.PutRequirement(&Requirement{ID: "r2", DocumentID: "d1", Text: "should be fast", Type: "performance"})
	_ = s.PutRequirement(&Requirement{ID: "r3", DocumentID: "d2", Text: "may fail", Type: "safety"})

	got, ok := s.GetRequirement("r1")
	if !ok {
		t.Fatal("requirement not found")
	}
	if got.Type != "functional" {
		t.Errorf("expected functional, got %s", got.Type)
	}

	byDoc := s.RequirementsByDocument("d1")
	if len(byDoc) != 2 {
		t.Errorf("expected 2 requirements for d1, got %d", len(byDoc))
	}

	all := s.AllRequirements()
	if len(all) != 3 {
		t.Errorf("expected 3 total requirements, got %d", len(all))
	}
}

func TestTraces(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutTrace(&Trace{ID: "t1", SourceID: "r1", TargetID: "r2", Type: "satisfies", Confidence: 0.9})
	_ = s.PutTrace(&Trace{ID: "t2", SourceID: "r1", TargetID: "r3", Type: "refines", Confidence: 0.7})
	_ = s.PutTrace(&Trace{ID: "t3", SourceID: "r4", TargetID: "r5", Type: "conflicts", Confidence: 0.5})

	from := s.TracesFrom("r1")
	if len(from) != 2 {
		t.Errorf("expected 2 traces from r1, got %d", len(from))
	}

	all := s.AllTraces()
	if len(all) != 3 {
		t.Errorf("expected 3 total traces, got %d", len(all))
	}
}

func TestGaps(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutGap(&ComplianceGap{ID: "g1", Standard: "ISO26262", Clause: "4.1", Severity: "critical"})
	_ = s.PutGap(&ComplianceGap{ID: "g2", Standard: "ASPICE", Clause: "SWE.1", Severity: "major"})

	all := s.AllGaps()
	if len(all) != 2 {
		t.Errorf("expected 2 gaps, got %d", len(all))
	}
}

func TestRisks(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutRisk(&SupplierRisk{ID: "risk1", SupplierName: "Acme", DocumentID: "d1", Score: 72.5})

	all := s.AllRisks()
	if len(all) != 1 {
		t.Errorf("expected 1 risk, got %d", len(all))
	}
	if all[0].Score != 72.5 {
		t.Errorf("expected score 72.5, got %f", all[0].Score)
	}
}

func TestStats(t *testing.T) {
	s, _ := Open(t.TempDir())

	_ = s.PutDocument(&Document{ID: "d1"})
	_ = s.PutChunk(&Chunk{ID: "c1", DocumentID: "d1"})
	_ = s.PutRequirement(&Requirement{ID: "r1", DocumentID: "d1"})
	_ = s.PutTrace(&Trace{ID: "t1"})
	_ = s.PutGap(&ComplianceGap{ID: "g1"})
	_ = s.PutRisk(&SupplierRisk{ID: "risk1"})

	stats := s.Stats()
	cases := map[string]int{
		"documents": 1, "chunks": 1, "requirements": 1,
		"traces": 1, "gaps": 1, "risks": 1,
	}
	for k, want := range cases {
		if stats[k] != want {
			t.Errorf("stats[%s]: expected %d, got %d", k, want, stats[k])
		}
	}
}

func TestPersistence(t *testing.T) {
	dir := t.TempDir()

	s1, err := Open(dir)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	_ = s1.PutDocument(&Document{ID: "d1", Name: "persist.pdf", Type: "pdf"})
	_ = s1.PutTrace(&Trace{ID: "t1", SourceID: "r1", TargetID: "r2", Type: "satisfies"})

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	doc, ok := s2.GetDocument("d1")
	if !ok {
		t.Fatal("document not persisted across Open")
	}
	if doc.Name != "persist.pdf" {
		t.Errorf("expected persist.pdf, got %s", doc.Name)
	}
	traces := s2.TracesFrom("r1")
	if len(traces) != 1 {
		t.Errorf("expected 1 persisted trace, got %d", len(traces))
	}
}

func TestPublicSave(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)

	_ = s.PutDocument(&Document{ID: "d1", Name: "doc.pdf"})
	if err := s.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	s2, _ := Open(dir)
	if _, ok := s2.GetDocument("d1"); !ok {
		t.Error("document not found after explicit Save")
	}
}
