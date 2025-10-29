package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store persists scanning progress so interrupted runs can resume.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore constructs a Store backed by the provided filesystem path.
// If path is empty, a default under $HOME/.reposecretscan/state.json is used.
func NewStore(path string) (*Store, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home dir: %w", err)
		}
		path = filepath.Join(home, ".reposecretscan", "state.json")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	return &Store{path: path}, nil
}

type stateFile struct {
	Repositories map[string]repositoryState `json:"repositories"`
}

type repositoryState struct {
	LastProcessedCommit string          `json:"last_processed_commit"`
	ProcessedCommits    map[string]bool `json:"processed_commits,omitempty"`
}

func (s *Store) loadFile() (*stateFile, error) {
	data := &stateFile{
		Repositories: map[string]repositoryState{},
	}

	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return data, nil
		}
		return nil, fmt.Errorf("read state file: %w", err)
	}
	if len(content) == 0 {
		return data, nil
	}
	if err := json.Unmarshal(content, data); err != nil {
		return nil, fmt.Errorf("parse state file: %w", err)
	}
	if data.Repositories == nil {
		data.Repositories = map[string]repositoryState{}
	}
	return data, nil
}

func (s *Store) saveFile(sf *stateFile) error {
	payload, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := os.WriteFile(s.path, payload, 0o644); err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	return nil
}

// LoadLastCommit returns the last processed commit for a repository URL.
func (s *Store) LoadLastCommit(repo string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf, err := s.loadFile()
	if err != nil {
		return "", err
	}
	state, ok := sf.Repositories[repo]
	if !ok {
		return "", nil
	}
	return state.LastProcessedCommit, nil
}

// SaveLastCommit persists the last processed commit for a repository URL.
func (s *Store) SaveLastCommit(repo, commit string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf, err := s.loadFile()
	if err != nil {
		return err
	}
	if sf.Repositories == nil {
		sf.Repositories = map[string]repositoryState{}
	}
	state := sf.Repositories[repo]
	state.LastProcessedCommit = commit
	sf.Repositories[repo] = state
	return s.saveFile(sf)
}

// Clear removes any saved commit for the repository.
func (s *Store) Clear(repo string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf, err := s.loadFile()
	if err != nil {
		return err
	}
	delete(sf.Repositories, repo)
	return s.saveFile(sf)
}

// IsProcessed reports whether the given commit hash has already been scanned.
func (s *Store) IsProcessed(repo, commit string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf, err := s.loadFile()
	if err != nil {
		return false, err
	}
	state, ok := sf.Repositories[repo]
	if !ok {
		return false, nil
	}
	if state.ProcessedCommits == nil {
		return false, nil
	}
	return state.ProcessedCommits[commit], nil
}

// MarkProcessed records that the commit hash has been fully scanned.
func (s *Store) MarkProcessed(repo, commit string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf, err := s.loadFile()
	if err != nil {
		return err
	}
	if sf.Repositories == nil {
		sf.Repositories = map[string]repositoryState{}
	}
	state := sf.Repositories[repo]
	if state.ProcessedCommits == nil {
		state.ProcessedCommits = map[string]bool{}
	}
	state.ProcessedCommits[commit] = true
	state.LastProcessedCommit = commit
	sf.Repositories[repo] = state
	return s.saveFile(sf)
}
