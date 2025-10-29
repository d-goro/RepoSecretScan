package scanner

import (
	"testing"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/d-goro/RepoSecretScan/internal/config"
)

func TestDetectInLineDefaults(t *testing.T) {
	detectors, err := config.Load("")
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}

	commit := &object.Commit{
		Hash: plumbing.NewHash("1234567890abcdef1234567890abcdef12345678"),
		Author: object.Signature{
			Name:  "Tester",
			Email: "tester@example.com",
			When:  time.Unix(0, 0),
		},
		Message: "Add secrets",
	}

	cases := []struct {
		line  string
		typ   string
		value string
	}{
		{"ASIAJCVIKK2Z6PAUBDEQ", "aws_access_key_id", "ASIAJCVIKK2Z6PAUBDEQ"},
		{"DcCc9H6oCkGUSp3Rhmsx8NIfVG8kO2T/3jORxuZY", "aws_secret_access_key", "DcCc9H6oCkGUSp3Rhmsx8NIfVG8kO2T/3jORxuZY"},
		{"FQoDYXdzEPP//////////wEaDNiq11oUzqitIGSp7CKsAUoecwG4UGUhDYbo+leOoCr69T3zjxc3P4P0GM5nnHk7GX/qWtHngiwZ+qKTMsaB2LjyyR47CuAe8GZi2UKEk6aL5wyI3ZCZhUe+lRCBnG7bfPMtJ+70Ojyy6WfMdWaQwExFa/F8WfP2vChsJ3rO5zioqWkzT7qFyBK+qqhSFF7dmKzdYHW3mtfILjqeoLRmcjouNRGHdI/zdA6lZtiRKP4X0uDcEKzsfg/Z8Koow4Sl2QU=", "aws_session_token", "FQoDYXdzEPP//////////wEaDNiq11oUzqitIGSp7CKsAUoecwG4UGUhDYbo+leOoCr69T3zjxc3P4P0GM5nnHk7GX/qWtHngiwZ+qKTMsaB2LjyyR47CuAe8GZi2UKEk6aL5wyI3ZCZhUe+lRCBnG7bfPMtJ+70Ojyy6WfMdWaQwExFa/F8WfP2vChsJ3rO5zioqWkzT7qFyBK+qqhSFF7dmKzdYHW3mtfILjqeoLRmcjouNRGHdI/zdA6lZtiRKP4X0uDcEKzsfg/Z8Koow4Sl2QU="},
	}

	for _, tc := range cases {
		t.Run(tc.typ, func(t *testing.T) {
			findings := detectInLine(detectors, commit, "file.txt", 10, tc.line)
			if len(findings) == 0 {
				t.Fatalf("expected finding for %s", tc.typ)
			}
			found := false
			var values []string
			for _, f := range findings {
				values = append(values, f.SecretValue)
				if f.SecretType == tc.typ && f.SecretValue == tc.value {
					found = true
					if f.LineNumber != 10 {
						t.Fatalf("unexpected line number: %d", f.LineNumber)
					}
				}
			}
			if !found {
				t.Fatalf("detector for %s did not return expected value; got %v", tc.typ, values)
			}
		})
	}
}
