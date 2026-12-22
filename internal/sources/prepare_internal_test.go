// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestPlaceLostRace gives place a target that another call placed first: the
// rename fails and place succeeds.
func TestPlaceLostRace(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	target := filepath.Join(parent, "dir")
	tmp := filepath.Join(parent, tempPrefix+"mine")

	for _, d := range []string{filepath.Join(target, "a"), filepath.Join(tmp, "b")} {
		err := os.MkdirAll(d, 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := place(tmp, target)
	if err != nil {
		t.Fatalf("lost race: %v", err)
	}

	_, err = os.Stat(filepath.Join(target, "a"))
	if err != nil {
		t.Errorf("first folder replaced: %v", err)
	}

	err = place(filepath.Join(parent, "missing"), filepath.Join(parent, "other"))
	if err == nil {
		t.Error("rename of a missing folder: no error")
	}
}

// TestFileErrors gives the file helpers paths that the system refuses.
func TestFileErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file")

	err := os.WriteFile(file, nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	empty := func() io.Reader { return strings.NewReader("") } // one reader per case
	fail := func(string) error { return errFill }

	cases := map[string]func() error{
		"build below a file":       func() error { return build(filepath.Join(file, "x"), nil) },
		"setModes of nothing":      func() error { return setModes(filepath.Join(dir, "missing")) },
		"writeFile below a file":   func() error { return writeFile(filepath.Join(file, "x"), empty(), 0) },
		"writeFile onto a folder":  func() error { return writeFile(dir, empty(), 0) },
		"build with a failed fill": func() error { return build(filepath.Join(dir, "t"), fail) },
	}

	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if call() == nil {
				t.Error("no error")
			}
		})
	}
}

var errFill = errors.New("fill failed")

func writeTestFile(t *testing.T, p, body string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(p), 0o750)
	if err == nil {
		err = os.WriteFile(p, []byte(body), 0o600)
	}

	if err != nil {
		t.Fatal(err)
	}
}

// TestApplyIgnoresUserConfig gives git apply a HOME whose .gitconfig sets
// apply.whitespace=fix. The patch must apply as it is, so that the prepared
// copy depends only on the recipe.
func TestApplyIgnoresUserConfig(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	writeTestFile(t, filepath.Join(home, ".gitconfig"), "[apply]\n\twhitespace = fix\n")

	parent := t.TempDir()
	dir := filepath.Join(parent, "copy")
	writeTestFile(t, filepath.Join(dir, "f.txt"), "old\n")

	file := filepath.Join(t.TempDir(), "p.patch")
	writeTestFile(t, file, "diff --git a/f.txt b/f.txt\n--- a/f.txt\n+++ b/f.txt\n@@ -1 +1 @@\n-old\n+new   \n")

	cmd := applyCommand(t.Context(), dir, parent, file)

	for _, kv := range []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull} {
		if !slices.Contains(cmd.Env, kv) {
			t.Errorf("env has no %s", kv)
		}
	}

	cmd.Env = append(cmd.Env, "HOME="+home, "XDG_CONFIG_HOME="+home)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	data, err := os.ReadFile(filepath.Join(dir, "f.txt")) //nolint:gosec // a test path
	if err != nil || string(data) != "new   \n" {
		t.Errorf("f.txt %q (%v), want the trailing spaces kept", data, err)
	}
}

// tinyArchive writes a .tar.gz file with one regular file for each body.
func tinyArchive(t *testing.T, bodies ...string) string {
	t.Helper()

	var buf bytes.Buffer

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for i, b := range bodies {
		err := tw.WriteHeader(&tar.Header{Name: "f" + strconv.Itoa(i), Mode: 0o644, Size: int64(len(b))})
		if err == nil {
			_, err = tw.Write([]byte(b))
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	err := errors.Join(tw.Close(), gz.Close())
	if err != nil {
		t.Fatal(err)
	}

	p := filepath.Join(t.TempDir(), "a.tar.gz")
	writeTestFile(t, p, buf.String())

	return p
}

func TestUnpackLimit(t *testing.T) {
	t.Parallel()

	s := &Spec{Name: "x"}
	archive := tinyArchive(t, "123456", "123456")

	err := unpack(s, "a.tar.gz", archive, t.TempDir(), 12)
	if err != nil {
		t.Fatalf("at the limit: %v", err)
	}

	err = unpack(s, "a.tar.gz", archive, t.TempDir(), 11)

	ae, ok := errors.AsType[*ArchiveError](err)
	if !ok || !errors.Is(err, ErrArchive) ||
		ae.Error() != "x: archive a.tar.gz: entry f1 makes the unpacked size larger than 11 bytes" {
		t.Fatalf("got %v, want an ArchiveError for f1", err)
	}
}

func TestDownloadLimit(t *testing.T) {
	t.Parallel()

	body := []byte("0123456789")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body) //nolint:errcheck // a failed write to a test client has no handler
	}))
	t.Cleanup(srv.Close)

	sum := sha256.Sum256(body)
	want := hex.EncodeToString(sum[:])
	s := &Spec{Name: "x", URL: srv.URL}

	for _, c := range []struct {
		name  string
		limit int64
		fail  bool
	}{{"at the limit", 10, false}, {"over the limit", 9, true}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			f := &Fetcher{CacheDir: t.TempDir()}

			_, err := f.download(t.Context(), s, "v1.0.0", "a.tar.gz", want, c.limit)
			if !c.fail {
				if err != nil {
					t.Fatal(err)
				}

				return
			}

			he, ok := errors.AsType[*HTTPError](err)
			if !ok || !errors.Is(err, ErrHTTP) ||
				he.Error() != "x: GET "+srv.URL+"/releases/download/v1.0.0/a.tar.gz: response is larger than 9 bytes" {
				t.Fatalf("got %v, want an HTTPError for the size", err)
			}

			entries, err := os.ReadDir(filepath.Join(f.CacheDir, "downloads"))
			if err != nil || len(entries) != 0 {
				t.Errorf("downloads holds %v (%v), want nothing", entries, err)
			}
		})
	}
}
