# agents

- Go GitHub CLI extension. Entry point `cmd/main.go`; fetching, normalising and rendering in `internal/`; the Bubble Tea UI in `internal/tui/`.
- Every output (JSON, Markdown, `--save`, explorer) renders `BuildOutput` from `internal/normalize.go`. Change comment shaping there, not in a renderer.
- A change is right when `go vet ./... && go test ./...` passes and `gofmt -l .` prints nothing.
- Turn a reported export bug into a test in `internal/normalize_test.go` before fixing it.

Delegation principles: [the delegation manifesto](https://github.com/Quisharoo/delegation-manifesto).
Enforce them with the strongest mechanism that fits (types, generated copies, behaviour tests), never a regex over source.
When a breach slips through, the fix adds the check that would have caught it, and that check's failure names the principle and the fix.

## Review guidelines

- A new second owner of an existing decision is a blocking finding.
