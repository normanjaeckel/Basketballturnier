package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorePersistence(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "tourn-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "tournament.json")
	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	err = store.WithWrite(func(tr *Tournament) error {
		tr.Players = []string{"A", "B", "C", "D", "E"}
		tr.Started = true
		return nil
	})
	if err != nil {
		t.Fatalf("failed to write: %v", err)
	}

	// Load new store instance
	store2, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to load store: %v", err)
	}

	store2.WithRead(func(tr *Tournament) {
		if !tr.Started {
			t.Errorf("expected started to be true")
		}
		if len(tr.Players) != 5 {
			t.Errorf("expected 5 players, got %d", len(tr.Players))
		}
	})
}
