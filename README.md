# gh pr comments

A GitHub CLI extension that exports every comment, review and review comment on a pull request as JSON or Markdown, for people and for AI agents.

Install with `gh extension install Quisharoo/gh-pr-comments`. From the target repository, run `gh pr-comments` in a terminal to pick a pull request and browse its comments.

To export a specific pull request, replace `123` with its number.

```sh
gh pr-comments --pr 123 > comments.json
gh pr-comments --pr 123 --text > comments.md
```

Use redirection for files you want to keep. `--save` only accepts open pull requests and can delete saved files for closed pull requests.

Run `gh pr-comments --help` for options. See [AGENTS.md](AGENTS.md) for test and formatting commands.

## license

MIT, see [LICENSE](LICENSE).
