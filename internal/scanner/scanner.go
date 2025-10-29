package scanner

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/d-goro/RepoSecretScan/internal/config"
	"github.com/d-goro/RepoSecretScan/internal/gitutil"
	"github.com/d-goro/RepoSecretScan/internal/state"
)

// Finding represents a secret leak discovered in a commit diff.
type Finding struct {
	SecretType   string    `json:"secret_type"`
	SecretValue  string    `json:"secret_value"`
	CommitHash   string    `json:"commit_hash"`
	CommitAuthor string    `json:"commit_author"`
	CommitEmail  string    `json:"commit_email"`
	CommitTime   time.Time `json:"commit_time"`
	CommitMsg    string    `json:"commit_message"`
	FilePath     string    `json:"file_path"`
	LineNumber   int       `json:"line_number"`
	LineContent  string    `json:"line_content"`
}

// Options configure the scanning run.
type Options struct {
	RepoURL  string
	Username string
	Password string
	Config   []config.CompiledSecretType
	State    *state.Store
	Reset    bool
}

// Run executes the scan using the provided options and returns any findings.
func Run(opts Options) ([]Finding, error) {
	if opts.RepoURL == "" {
		return nil, fmt.Errorf("repo URL required")
	}
	if len(opts.Config) == 0 {
		return nil, fmt.Errorf("no secret detectors configured")
	}

	if opts.State != nil && opts.Reset {
		if err := opts.State.Clear(opts.RepoURL); err != nil {
			return nil, fmt.Errorf("reset state: %w", err)
		}
	}

	repo, err := gitutil.Clone(opts.RepoURL, opts.Username, opts.Password)
	if err != nil {
		return nil, err
	}
	defer repo.Close() // best effort cleanup of clone

	findings, err := scanRepository(repo.Repo(), opts)
	if err != nil {
		return nil, err
	}

	if opts.State != nil {
		if err := opts.State.Clear(opts.RepoURL); err != nil {
			return nil, fmt.Errorf("finalize state: %w", err)
		}
	}

	return findings, nil
}

func scanRepository(r *git.Repository, opts Options) ([]Finding, error) {
	iter, err := r.Log(&git.LogOptions{
		Order: git.LogOrderCommitterTime,
	})
	if err != nil {
		return nil, fmt.Errorf("list commits: %w", err)
	}
	defer iter.Close()

	var findings []Finding
	for {
		commit, err := iter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("iterate commits: %w", err)
		}

		if opts.State != nil {
			done, err := opts.State.IsProcessed(opts.RepoURL, commit.Hash.String())
			if err != nil {
				return nil, err
			}
			if done {
				continue
			}
		}

		commitFindings, err := scanCommit(commit, opts.Config)
		if err != nil {
			return nil, fmt.Errorf("scan commit %s: %w", commit.Hash, err)
		}
		findings = append(findings, commitFindings...)

		if opts.State != nil {
			if err := opts.State.MarkProcessed(opts.RepoURL, commit.Hash.String()); err != nil {
				return nil, err
			}
		}
	}

	return findings, nil
}

func scanCommit(commit *object.Commit, detectors []config.CompiledSecretType) ([]Finding, error) {
	parent, err := commit.Parent(0)
	switch err {
	case nil:
		return scanCommitWithParent(commit, parent, detectors)
	case object.ErrParentNotFound:
		return scanRootCommit(commit, detectors)
	default:
		return nil, fmt.Errorf("get parent: %w", err)
	}
}

func scanCommitWithParent(commit, parent *object.Commit, detectors []config.CompiledSecretType) ([]Finding, error) {
	patch, err := parent.Patch(commit)
	if err != nil {
		return nil, fmt.Errorf("build patch: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(patch.String()))
	var findings []Finding
	currentFile := ""
	currentLine := 0
	hunkHeader := regexp.MustCompile(`\+(\d+)(?:,(\d+))?`)

	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "diff --git"):
			currentFile = ""
			currentLine = 0
		case strings.HasPrefix(line, "+++ "):
			currentFile = parseFilePath(line)
			currentLine = 0
		case strings.HasPrefix(line, "@@"):
			matches := hunkHeader.FindStringSubmatch(line)
			if len(matches) >= 2 {
				start, _ := strconv.Atoi(matches[1])
				currentLine = start - 1
			}
		case strings.HasPrefix(line, "+"):
			if strings.HasPrefix(line, "+++") {
				continue
			}
			currentLine++
			payload := line[1:]
			if payload == "" {
				continue
			}
			findings = append(findings, detectInLine(detectors, commit, currentFile, currentLine, payload)...)
		case strings.HasPrefix(line, " "):
			currentLine++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan patch: %w", err)
	}
	return findings, nil
}

func scanRootCommit(commit *object.Commit, detectors []config.CompiledSecretType) ([]Finding, error) {
	files, err := commit.Files()
	if err != nil {
		return nil, fmt.Errorf("list root files: %w", err)
	}

	var findings []Finding
	err = files.ForEach(func(f *object.File) error {
		reader, err := f.Reader()
		if err != nil {
			return fmt.Errorf("read file %s: %w", f.Name, err)
		}
		defer reader.Close()

		content, err := io.ReadAll(reader)
		if err != nil {
			return fmt.Errorf("read file %s: %w", f.Name, err)
		}

		lines := strings.Split(string(content), "\n")
		for idx, line := range lines {
			if line == "" {
				continue
			}
			findings = append(findings, detectInLine(detectors, commit, f.Name, idx+1, line)...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}

func detectInLine(detectors []config.CompiledSecretType, commit *object.Commit, filePath string, lineNumber int, line string) []Finding {
	var findings []Finding
	for _, detector := range detectors {
		indexMatches := detector.Regex.FindAllStringSubmatchIndex(line, -1)
		for _, idxs := range indexMatches {
			if len(idxs) == 0 {
				continue
			}
			start := idxs[0]
			end := idxs[1]
			if start < 0 || end < 0 || start >= end || start >= len(line) {
				continue
			}
			value := line[start:end]
			for i := 2; i+1 < len(idxs); i += 2 {
				subStart := idxs[i]
				subEnd := idxs[i+1]
				if subStart >= 0 && subEnd >= 0 && subStart < subEnd && subStart < len(line) {
					value = line[subStart:subEnd]
					start = subStart
					end = subEnd
					break
				}
			}
			if len(value) == 0 {
				continue
			}
			if len(value) == 40 {
				if start > 0 && isBase64Char(line[start-1]) {
					continue
				}
				if end < len(line) && isBase64Char(line[end]) {
					continue
				}
			}
			findings = append(findings, Finding{
				SecretType:   detector.Name,
				SecretValue:  value,
				CommitHash:   commit.Hash.String(),
				CommitAuthor: commit.Author.Name,
				CommitEmail:  commit.Author.Email,
				CommitTime:   commit.Author.When,
				CommitMsg:    commit.Message,
				FilePath:     filePath,
				LineNumber:   lineNumber,
				LineContent:  line,
			})
		}
	}
	return findings
}

func isBase64Char(b byte) bool {
	switch {
	case b >= 'A' && b <= 'Z':
		return true
	case b >= 'a' && b <= 'z':
		return true
	case b >= '0' && b <= '9':
		return true
	case b == '+' || b == '/' || b == '=':
		return true
	default:
		return false
	}
}

func parseFilePath(line string) string {
	parts := strings.SplitN(line, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	path := strings.TrimSpace(parts[1])
	switch {
	case strings.HasPrefix(path, "b/"):
		return strings.TrimPrefix(path, "b/")
	case path == "/dev/null":
		return ""
	default:
		return path
	}
}
