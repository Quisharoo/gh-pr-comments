package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	ghprcomments "github.com/Quisharoo/gh-pr-comments/internal"
	"github.com/google/go-github/v61/github"
)

func TestNormalizeArgs(t *testing.T) {
	testCases := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "gh extension invocation",
			input: []string{"prcomments", "--flat"},
			want:  []string{"--flat"},
		},
		{
			name:  "binary name injected",
			input: []string{"gh-prcomments", "--text"},
			want:  []string{"--text"},
		},
		{
			name:  "legacy binary name injected",
			input: []string{"gh-pr-comments", "--text"},
			want:  []string{"--text"},
		},
		{
			name:  "no injected command",
			input: []string{"--save"},
			want:  []string{"--save"},
		},
		{
			name:  "non matching leading token left intact",
			input: []string{"some-arg", "--flat"},
			want:  []string{"some-arg", "--flat"},
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeArgs(tc.input)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("normalizeArgs(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// fakeGitHub serves the REST endpoints the fetcher reads. prs maps
// "owner/repo" to the pull request numbers that exist there; failing repos
// answer every request with a 500.
func fakeGitHub(t *testing.T, prs map[string][]int, failing ...string) deps {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/{owner}/{repo}/{kind}/{number}/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		full := r.PathValue("owner") + "/" + r.PathValue("repo")
		if slices.Contains(failing, full) {
			http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
			return
		}
		number, _ := strconv.Atoi(r.PathValue("number"))
		if !slices.Contains(prs[full], number) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.PathValue("kind") == "pulls" && r.PathValue("rest") == "":
			fmt.Fprintf(w, `{"number":%d,"title":"Fix it","state":"open","user":{"login":"dev"},"html_url":"https://github.com/%s/pull/%d","base":{"ref":"main","repo":{"name":%q,"owner":{"login":%q}}},"head":{"ref":"fix"}}`,
				number, full, number, r.PathValue("repo"), r.PathValue("owner"))
		case r.PathValue("kind") == "issues" && r.PathValue("rest") == "comments":
			fmt.Fprintf(w, `[{"id":1,"body":"<p>Please rename <b>%s</b></p>","user":{"login":"reviewer"},"created_at":"2025-01-02T03:04:05Z","html_url":"https://github.com/%s/pull/%d#issuecomment-1"}]`, full, full, number)
		default:
			fmt.Fprint(w, `[]`)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	var repos []ghprcomments.Repository
	for full := range prs {
		owner, name, _ := strings.Cut(full, "/")
		repos = append(repos, ghprcomments.Repository{Owner: owner, Name: name, Path: t.TempDir()})
	}
	for _, full := range failing {
		owner, name, _ := strings.Cut(full, "/")
		repos = append(repos, ghprcomments.Repository{Owner: owner, Name: name, Path: t.TempDir()})
	}
	slices.SortFunc(repos, func(a, b ghprcomments.Repository) int { return strings.Compare(a.Owner+a.Name, b.Owner+b.Name) })

	return deps{
		newFetcher: func(context.Context) (*ghprcomments.Fetcher, error) {
			client := github.NewClient(nil)
			base, err := url.Parse(srv.URL + "/")
			if err != nil {
				return nil, err
			}
			client.BaseURL = base
			return ghprcomments.NewFetcher(client), nil
		},
		detectRepos: func(context.Context) ([]ghprcomments.Repository, error) { return repos, nil },
		interactive: func(io.Writer) bool { return false },
	}
}

func runFake(t *testing.T, d deps, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := runWith(args, strings.NewReader(""), &out, &errOut, d)
	return out.String(), errOut.String(), err
}

func TestHelpPrintsUsageAndSucceeds(t *testing.T) {
	for _, arg := range []string{"--help", "-h"} {
		out, errOut, err := runFake(t, deps{}, arg)
		if err != nil {
			t.Fatalf("%s: got error %v, want nil", arg, err)
		}
		if !strings.Contains(out, "-pr int") {
			t.Fatalf("%s: usage missing from stdout: %q", arg, out)
		}
		if errOut != "" {
			t.Fatalf("%s: unexpected stderr %q", arg, errOut)
		}
	}
}

func TestUnknownFlagFailsWithUsageOnStderr(t *testing.T) {
	// --strip-html was removed: bodies are always exported as plain text.
	out, errOut, err := runFake(t, deps{}, "--strip-html")
	if err == nil {
		t.Fatal("expected an error for an unknown flag")
	}
	if out != "" || !strings.Contains(errOut, "-pr int") {
		t.Fatalf("stdout %q, stderr %q", out, errOut)
	}
}

func TestPRFlagFindsThePullRequestInTheOneRepoThatHasIt(t *testing.T) {
	d := fakeGitHub(t, map[string][]int{"a/one": {}, "b/two": {7}, "c/three": {8}})
	out, _, err := runFake(t, d, "--pr", "7")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	var got ghprcomments.Output
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.PR.Repo != "b/two" || got.PR.Number != 7 || got.CommentCount != 1 {
		t.Fatalf("wrong pull request: %+v", got.PR)
	}
	if body := got.Comments[0].Comments[0].BodyText; body != "Please rename b/two" {
		t.Fatalf("body not exported as plain text: %q", body)
	}
}

func TestPRFlagWithOneRepoRendersMarkdown(t *testing.T) {
	d := fakeGitHub(t, map[string][]int{"a/one": {3}})
	out, _, err := runFake(t, d, "--pr", "3", "--text")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out, "Please rename a/one") || strings.Contains(out, "<b>") {
		t.Fatalf("markdown output wrong: %q", out)
	}
}

func TestPRFlagAcrossReposErrors(t *testing.T) {
	cases := []struct {
		name    string
		prs     map[string][]int
		failing []string
		want    string
	}{
		{"in several repos", map[string][]int{"a/one": {7}, "b/two": {7}}, nil, "found in multiple repositories"},
		{"in no repo", map[string][]int{"a/one": {1}, "b/two": {2}}, nil, "pull request #7 not found"},
		{"lookup fails", map[string][]int{"a/one": {1}}, []string{"z/bad"}, "z/bad:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := runFake(t, fakeGitHub(t, tc.prs, tc.failing...), "--pr", "7")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestPRFlagIgnoresAFailingRepoWhenAnotherHasThePullRequest(t *testing.T) {
	d := fakeGitHub(t, map[string][]int{"a/one": {7}}, "z/bad")
	out, _, err := runFake(t, d, "--pr", "7", "--flat")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out, "Please rename a/one") {
		t.Fatalf("flat output wrong: %s", out)
	}
}
