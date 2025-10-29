# RepoSecretScan

RepoSecretScan is a Go command line tool that scans a Git repository's commit history (newest first) to flag leaked secrets such as AWS credentials. Secrets are configurable via simple regex definitions, scanning results include commit metadata, and interrupted scans resume where they left off.

## Prerequisites

- Go 1.21+ (tested with Go 1.25.x)
- GitHub access to the repositories you plan to scan (public access is enough for public repos)

## Quick Start

```bash
go build -o secret-scan ./cmd/secret-scan
./secret-scan -repo https://github.com/d-goro/repo-with-aws-secret.git
```

Results default to a table view. Use `-format json` for JSON output or `-out findings.json` to write findings to a file.

### Secret Definitions

Secret detectors are defined in YAML and can be overridden with `-config`. By default the tool looks for `secret-config.yml` alongside the executable (falling back to the current directory). Drop your own file there or pass `-config /path/to/file` explicitly.

Example custom configuration:

```yaml
secret_types:
  - name: example_token
    description: Example access token
    regex: "EXAMPLE-[0-9A-F]{32}"
  - name: custom_api_key
    regex: "(?m)api_key\\s*[:=]\\s*([A-Za-z0-9]{24})"
```

Add as many `secret_types` entries as you like; each must specify a unique `name` and a `regex` that matches the leaked value. Place the file next to the binary (named `secret-config.yml`) or supply its path with `-config`.

### Resume State

The scanner records progress in `~/.reposecretscan/state.json` so interrupted runs resume where they left off. After a successful scan the state is automatically cleared, ensuring the next run starts from the beginning. Use `-no-state` to disable persistence entirely or `-reset` to drop any stale progress before scanning.

## Testing

Both unit and end-to-end tests are provided. The end-to-end test clones `d-goro/repo-with-aws-secret` and verifies the detector pipeline.

```bash
go test ./...
```

Skip the E2E test with either `go test -short ./...` or `SKIP_E2E=1 go test ./...`.

## Container Usage

A Dockerfile is included. Build and run with:

```bash
docker build -t reposecretscan .
docker run --rm reposecretscan -repo https://github.com/d-goro/repo-with-aws-secret.git
```

Mount your own configuration or state file with `-v host-path:/app/state` and pass `-config /app/state/config.yml` if needed.
