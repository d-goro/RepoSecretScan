package gitutil

import (
	"fmt"
	"os"
	"path/filepath"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

// Repository holds the cloned repository information.
type Repository struct {
	Path string
	repo *git.Repository
}

// Clone clones the repository URL into a temporary directory.
// If username or password are empty, anonymous clone is attempted.
func Clone(url, username, password string) (*Repository, error) {
	dir, err := os.MkdirTemp("", "repo-scan-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	cloneOptions := &git.CloneOptions{
		URL:   url,
		Depth: 0,
	}

	if username != "" || password != "" {
		cloneOptions.Auth = &http.BasicAuth{
			Username: username,
			Password: password,
		}
	}

	repo, err := git.PlainClone(dir, false, cloneOptions)
	if err != nil {
		os.RemoveAll(dir) // best effort to avoid leaks
		return nil, fmt.Errorf("clone repo: %w", err)
	}

	return &Repository{
		Path: dir,
		repo: repo,
	}, nil
}

// Close removes the temporary clone directory.
func (r *Repository) Close() error {
	if r == nil {
		return nil
	}
	return os.RemoveAll(r.Path)
}

// PathFor returns the absolute path for a file inside the repository.
func (r *Repository) PathFor(rel string) string {
	return filepath.Join(r.Path, rel)
}

// Repo exposes the underlying go-git repository for advanced operations.
func (r *Repository) Repo() *git.Repository {
	return r.repo
}
