package gitcli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// newRepo makes an empty repository in a temporary directory. The user's git
// configuration is ignored so the tests do not depend on it.
func newRepo(t *testing.T) *Repo {
	t.Helper()

	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Ada")
	t.Setenv("GIT_AUTHOR_EMAIL", "ada@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Ada")
	t.Setenv("GIT_COMMITTER_EMAIL", "ada@example.com")

	r := &Repo{Dir: t.TempDir()}
	g(t, r, "init", "-q", "-b", "main")

	return r
}

// g runs git in the repository and fails the test on error.
func g(t *testing.T, r *Repo, args ...string) string {
	t.Helper()

	out, err := r.run(context.Background(), "", args...)
	if err != nil {
		t.Fatal(err)
	}

	return out
}

// write creates or replaces a file, making parent directories.
func write(t *testing.T, r *Repo, name, content string) {
	t.Helper()

	path := filepath.Join(r.Dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// commitAll stages everything and commits with a fixed, increasing date.
func commitAll(t *testing.T, r *Repo, n int, msg string) {
	t.Helper()

	date := fmt.Sprintf("2026-01-%02dT12:00:00Z", n)
	t.Setenv("GIT_AUTHOR_DATE", date)
	t.Setenv("GIT_COMMITTER_DATE", date)

	g(t, r, "add", "-A")
	g(t, r, "commit", "-q", "-m", msg)
}

// lines builds a text of n numbered lines.
func lines(n int) string {
	var s string

	for i := 1; i <= n; i++ {
		s += fmt.Sprintf("line %d\n", i)
	}

	return s
}
