package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d-goro/RepoSecretScan/internal/config"
	"github.com/d-goro/RepoSecretScan/internal/scanner"
	"github.com/d-goro/RepoSecretScan/internal/state"
)

func TestEndToEndScan(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end test in short mode")
	}
	if os.Getenv("SKIP_E2E") == "1" {
		t.Skip("SKIP_E2E set")
	}

	repoURL := "https://github.com/d-goro/repo-with-aws-secret.git"

	detectors, err := config.Load("")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	statePath := filepath.Join(t.TempDir(), "state.json")
	store, err := state.NewStore(statePath)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	results, err := scanner.Run(scanner.Options{
		RepoURL: repoURL,
		Config:  detectors,
		State:   store,
		Reset:   true,
	})
	if err != nil {
		t.Fatalf("run scanner: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 findings in repo, got %d", len(results))
	}
	seen := map[string]bool{}
	for _, res := range results {
		seen[res.SecretType] = true
	}
	for _, typ := range []string{"aws_access_key_id", "aws_secret_access_key", "aws_session_token"} {
		if !seen[typ] {
			t.Fatalf("expected finding for %s", typ)
		}
	}

	// Ensure state cleared after successful run
	for _, res := range results {
		processed, err := store.IsProcessed(repoURL, res.CommitHash)
		if err != nil {
			t.Fatalf("check state cleared: %v", err)
		}
		if processed {
			t.Fatalf("expected state to be cleared after successful run")
		}
	}

	// Simulate interrupted run by marking a commit as processed before rerun
	if err := store.MarkProcessed(repoURL, results[0].CommitHash); err != nil {
		t.Fatalf("prime state: %v", err)
	}

	secondRun, err := scanner.Run(scanner.Options{
		RepoURL: repoURL,
		Config:  detectors,
		State:   store,
	})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if len(secondRun) != 2 {
		t.Fatalf("expected second run to skip processed commit, got %d findings", len(secondRun))
	}
	for _, res := range secondRun {
		if res.CommitHash == results[0].CommitHash {
			t.Fatalf("processed commit should have been skipped")
		}
	}

	for _, res := range append(secondRun, results[0]) {
		processed, err := store.IsProcessed(repoURL, res.CommitHash)
		if err != nil {
			t.Fatalf("state check after second run: %v", err)
		}
		if processed {
			t.Fatalf("state should be cleared after successful run")
		}
	}
}
