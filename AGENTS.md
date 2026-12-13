# agents

- Go GitHub CLI extension. Entry point `cmd/main.go`; fetching, normalising and rendering in `internal/`; the Bubble Tea UI in `internal/tui/`.
- Every output (JSON, Markdown, `--save`, explorer) renders `BuildOutput` from `internal/normalize.go`. Change comment shaping there, not in a renderer.
- A change is right when `go vet ./... && go test ./...` passes and `gofmt -l .` prints nothing.
- Turn a reported export bug into a test in `internal/normalize_test.go` before fixing it.
