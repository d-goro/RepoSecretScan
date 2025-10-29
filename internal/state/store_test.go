package state

import (
	"path/filepath"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	repo := "https://example.com/repo.git"
	commit := "abc123"

	if processed, err := store.IsProcessed(repo, commit); err != nil {
		t.Fatalf("IsProcessed initial: %v", err)
	} else if processed {
		t.Fatalf("expected commit to be unprocessed")
	}

	if err := store.MarkProcessed(repo, commit); err != nil {
		t.Fatalf("MarkProcessed: %v", err)
	}

	if processed, err := store.IsProcessed(repo, commit); err != nil {
		t.Fatalf("IsProcessed after mark: %v", err)
	} else if !processed {
		t.Fatalf("expected commit to be processed")
	}

	if last, err := store.LoadLastCommit(repo); err != nil {
		t.Fatalf("LoadLastCommit: %v", err)
	} else if last != commit {
		t.Fatalf("unexpected last commit: %s", last)
	}

	if err := store.Clear(repo); err != nil {
		t.Fatalf("Clear: %v", err)
	}

	if processed, err := store.IsProcessed(repo, commit); err != nil {
		t.Fatalf("IsProcessed after clear: %v", err)
	} else if processed {
		t.Fatalf("expected commit to be cleared")
	}
}
