# CLAUDE.md

## Development tools

- gofumpt is pinned with a Go `tool` directive in the isolated module
  `dev/tools/go.mod`, which does not touch the root `go.mod`. Run it as
  `make fmt` / `make fmt-check`, or `go tool -modfile=dev/tools/go.mod gofumpt`.
- golangci-lint is not a module tool: `make lint` installs the exact
  `GOLANGCI_LINT_VERSION` from the Makefile into `bin/` and runs it.
- Do not `go install` these tools, add them back to the root `go.mod`, or use
  globally installed binaries: other versions format and lint differently.
- `make update-tools` bumps everything in `dev/tools`; afterwards run
  `make fmt lint test` and review the `dev/tools/go.mod` / `go.sum` diff.
- Keep the `go` line of `go.mod` and `dev/tools/go.mod` equal.
