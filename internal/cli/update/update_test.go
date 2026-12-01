package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func testArchive(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0755, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRunReplacementAndFailures(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("tests POSIX executable permissions and replacement")
	}
	for _, tc := range []struct {
		name, member, body   string
		badDigest, wantError bool
	}{
		{name: "replace", member: "grepple", body: "new executable"},
		{name: "digest mismatch", member: "grepple", body: "new executable", badDigest: true, wantError: true},
		{name: "path traversal", member: "../grepple", body: "new executable", wantError: true},
		{name: "nested executable", member: "bin/grepple", body: "new executable", wantError: true},
		{name: "empty executable", member: "grepple", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := testArchive(t, tc.member, tc.body)
			sum := sha256.Sum256(payload)
			digest := fmt.Sprintf("%x", sum)
			if tc.badDigest {
				digest = strings.Repeat("0", 64)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/latest":
					fmt.Fprint(w, `{"tag_name":"v1.2.3","draft":false,"prerelease":false}`)
				case "/releases/download/v1.2.3/checksums.txt":
					fmt.Fprintf(w, "%s  grepple_1.2.3_linux_amd64.tar.gz\n", digest)
				case "/releases/download/v1.2.3/grepple_1.2.3_linux_amd64.tar.gz":
					_, _ = w.Write(payload)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			dir := t.TempDir()
			exe := filepath.Join(dir, "grepple")
			if err := os.WriteFile(exe, []byte("old executable"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(exe, 0751); err != nil {
				t.Fatal(err)
			}
			u := updater{client: server.Client(), apiURL: server.URL + "/latest", releaseRoot: server.URL + "/releases"}
			var output bytes.Buffer
			err := u.run(context.Background(), "1.2.2", "linux", "amd64", func() (string, error) { return exe, nil }, &output)
			if (err != nil) != tc.wantError {
				t.Fatalf("run error = %v, output = %q", err, output.String())
			}
			got, err := os.ReadFile(exe)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.body
			if tc.wantError {
				want = "old executable"
			}
			if string(got) != want {
				t.Fatalf("executable = %q, want %q", got, want)
			}
			info, err := os.Stat(exe)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0751 {
				t.Errorf("mode = %o, want 751", info.Mode().Perm())
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "grepple" {
				t.Errorf("temporary files remain: %v", entries)
			}
		})
	}
}

func TestRunNoOpDoesNotDownloadOrResolveExecutable(t *testing.T) {
	for _, current := range []string{"1.2.3", "v1.2.3", "1.2.4"} {
		t.Run(current, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.URL.Path != "/latest" {
					http.NotFound(w, r)
					return
				}
				fmt.Fprint(w, `{"tag_name":"v1.2.3"}`)
			}))
			defer server.Close()
			u := updater{client: server.Client(), apiURL: server.URL + "/latest", releaseRoot: server.URL + "/releases"}
			called := false
			err := u.run(context.Background(), current, "linux", "amd64", func() (string, error) { called = true; return "", fmt.Errorf("unexpected executable lookup") }, &bytes.Buffer{})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if called {
				t.Error("looked up executable for no-op")
			}
			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestRunRejectsUnsupportedInputs(t *testing.T) {
	for _, tc := range []struct{ name, current, goos, goarch, tag string }{
		{"dev", "dev", "linux", "amd64", "v1.2.3"},
		{"dirty", "1.2.2-dirty", "linux", "amd64", "v1.2.3"},
		{"describe", "v1.2.2-3-gabcdef", "linux", "amd64", "v1.2.3"},
		{"pseudo", "v0.0.0-20240101000000-abcdefabcdef", "linux", "amd64", "v1.2.3"},
		{"unsafe tag", "1.2.2", "linux", "amd64", "v1.2.3/../../other"},
		{"windows", "1.2.2", "windows", "amd64", "v1.2.3"},
		{"unsupported architecture", "1.2.2", "linux", "386", "v1.2.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/latest" {
					t.Errorf("unexpected download: %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				fmt.Fprintf(w, `{"tag_name":%q}`, tc.tag)
			}))
			defer server.Close()
			u := updater{client: server.Client(), apiURL: server.URL + "/latest", releaseRoot: server.URL + "/releases"}
			err := u.run(context.Background(), tc.current, tc.goos, tc.goarch, func() (string, error) { return "", fmt.Errorf("unexpected executable lookup") }, &bytes.Buffer{})
			if err == nil {
				t.Error("expected error")
			}
		})
	}
}
