// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package gitcache

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestCheckoutIgnoresUserConfig checks that the global git configuration of
// the user does not change the bytes that the checkout writes, and that a
// patch with LF line endings applies to the checked-out tree.
func TestCheckoutIgnoresUserConfig(t *testing.T) {
	t.Parallel()

	const (
		name     = "a.txt"
		content  = "one\ntwo\nthree\n"
		filePerm = 0o600
	)

	src := t.TempDir()

	err := os.WriteFile(filepath.Join(src, name), []byte(content), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	url, commit := testutil.GitRepo(t, src)

	home := t.TempDir()
	attrs := filepath.Join(home, "attributes")

	err = os.WriteFile(attrs, []byte("* text eol=crlf\n"), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	gitconfig := "[core]\n\tautocrlf = true\n\teol = crlf\n\tattributesFile = " + attrs + "\n"

	err = os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(gitconfig), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	var environ []string

	for _, kv := range testutil.WithoutGitVars(os.Environ()) {
		if !strings.HasPrefix(kv, "HOME=") && !strings.HasPrefix(kv, "XDG_CONFIG_HOME=") {
			environ = append(environ, kv)
		}
	}

	environ = append(environ, "HOME="+home, "XDG_CONFIG_HOME="+filepath.Join(home, "xdg"))
	cache := t.TempDir()

	err = fetchOne(t.Context(), environ, cache, Item{Name: "x", Git: url, Commit: commit})
	if err != nil {
		t.Fatal(err)
	}

	dir, err := Path(cache, url, commit)
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != content {
		t.Fatalf("checked-out bytes = %q, want %q", got, content)
	}

	patch := filepath.Join(t.TempDir(), "p.patch")
	diff := "--- a/a.txt\n+++ b/a.txt\n@@ -1,3 +1,4 @@\n one\n two\n+two and a half\n three\n"

	err = os.WriteFile(patch, []byte(diff), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(t.Context(), "git", "apply", "-p1", patch) //nolint:gosec // test arguments
	cmd.Dir = dir
	cmd.Env = append(childEnv(environ), "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir),
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git apply: %v\n%s", err, out)
	}
}
