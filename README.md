# gh pr comments

A GitHub CLI extension that exports every comment, review and review comment on a pull request as JSON or Markdown, for people and for AI agents.

## use

There are no prebuilt releases yet, so `gh extension install Quisharoo/gh-pr-comments` does not work. Build it from source with Go and install the local copy:

```sh
gh repo clone Quisharoo/gh-pr-comments
cd gh-pr-comments
go build -trimpath -o gh-pr-comments ./cmd
gh extension install .
```

It authenticates with `GH_TOKEN`, `GITHUB_TOKEN` or your `gh auth login` session, and honours `GH_HOST` and `GH_REPO`.

```sh
gh pr-comments                          # pick a PR, then browse its comments in a JSON explorer
gh pr-comments --pr 123                 # browse PR #123 directly
gh pr-comments --pr 123 > comments.json # JSON when piped
gh pr-comments --pr 123 --flat --no-interactive  # one flat array, newest first
gh pr-comments --pr 123 --text          # Markdown
gh pr-comments --pr 123 --save          # write the JSON to .pr-comments/, with YAML front matter
```

Press `?` in the explorer for keys and `/` to search.

Other flags:

- `--no-color` (or `NO_COLOR`) turns off colours.
- `--save-dir <path>` (or `GH_PR_COMMENTS_SAVE_DIR`) changes where `--save` writes.

`--save` only works for open pull requests. Each save also deletes saved files for pull requests that are no longer open.

## how it works

One export path serves every output. The CLI fetches issue comments, review comments and reviews, then `BuildOutput` in `internal/normalize.go` turns them into a single contract: PR metadata plus comments grouped by author, newest first. Each body is reduced to one line of plain text: HTML, code blocks, tables and rules go, and links become their label or host. That keeps the export small enough to paste into an agent. JSON, Markdown, saved files and the explorer all render this one output, so a cleaning fix lands everywhere.

It finds the repository the way `gh` does: `GH_REPO`, then `gh repo view`, then the git remote. Outside a repository it looks for git repos up to two folders down and lists open PRs across all of them, so one command works from a workspace folder.

## develop

```sh
go vet ./... && go test ./...
```

The tests need no GitHub account: API calls go to a local mock server, and comment cleaning is pinned by tests in `internal/normalize_test.go`. CI runs the same checks plus `gofmt`.

Pushing a `v*` tag runs `.github/workflows/release.yml`, which builds binaries for each platform and attaches them to a GitHub release so `gh extension install` works.

## license

MIT, see [LICENSE](LICENSE).
