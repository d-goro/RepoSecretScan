package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/d-goro/RepoSecretScan/internal/config"
	"github.com/d-goro/RepoSecretScan/internal/scanner"
	"github.com/d-goro/RepoSecretScan/internal/state"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		repoURL    string
		configPath string
		statePath  string
		reset      bool
		format     string
		username   string
		password   string
		disableSt  bool
		outputPath string
	)

	flag.StringVar(&repoURL, "repo", "", "Git repository URL to scan (can also be provided as positional argument)")
	flag.StringVar(&configPath, "config", "", "Path to YAML configuration file with secret definitions")
	flag.StringVar(&statePath, "state", "", "Path to resume state file (default ~/.reposecretscan/state.json)")
	flag.BoolVar(&reset, "reset", false, "Reset stored progress for the repository before scanning")
	flag.StringVar(&format, "format", "table", "Output format: table or json")
	flag.StringVar(&username, "username", "", "Git username for authenticated clones")
	flag.StringVar(&password, "password", "", "Git password or token for authenticated clones")
	flag.BoolVar(&disableSt, "no-state", false, "Disable tracking resume progress on disk")
	flag.StringVar(&outputPath, "out", "", "Write results to file instead of stdout")
	flag.Parse()

	if repoURL == "" && flag.NArg() > 0 {
		repoURL = flag.Arg(0)
	}
	if repoURL == "" {
		return fmt.Errorf("repository URL is required (use -repo or positional argument)")
	}
	if disableSt && reset {
		return fmt.Errorf("cannot use -reset when state tracking is disabled")
	}

	detectors, err := config.Load(configPath)
	if err != nil {
		return err
	}

	var st *state.Store
	if !disableSt {
		st, err = state.NewStore(statePath)
		if err != nil {
			return err
		}
	}

	results, err := scanner.Run(scanner.Options{
		RepoURL:  repoURL,
		Username: username,
		Password: password,
		Config:   detectors,
		State:    st,
		Reset:    reset,
	})
	if err != nil {
		return err
	}

	writer := os.Stdout
	if outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		writer = f
	}

	switch format {
	case "json":
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			return fmt.Errorf("encode json: %w", err)
		}
	default:
		if err := renderTable(writer, results); err != nil {
			return err
		}
		if len(results) == 0 && writer == os.Stdout {
			fmt.Fprintln(writer, "No secrets found.")
		}
	}

	return nil
}

func renderTable(w io.Writer, findings []scanner.Finding) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, err := fmt.Fprintln(tw, "COMMIT\tAUTHOR\tFILE\tLINE\tTYPE\tSECRET")
	if err != nil {
		return err
	}
	for _, f := range findings {
		secret := f.SecretValue
		if len(secret) > 20 {
			secret = secret[:20] + "..."
		}
		_, err := fmt.Fprintf(tw, "%.8s\t%s <%s>\t%s\t%d\t%s\t%s\n",
			f.CommitHash,
			f.CommitAuthor,
			f.CommitEmail,
			f.FilePath,
			f.LineNumber,
			f.SecretType,
			secret,
		)
		if err != nil {
			return err
		}
	}
	return tw.Flush()
}
