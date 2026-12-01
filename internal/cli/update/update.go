// Package update installs a newer published Grepple CLI release.
package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/greppleai/grepple/internal/cliruntime"
	"golang.org/x/mod/semver"
)

const (
	latestRelease = "https://api.github.com/repos/greppleai/grepple/releases/latest"
	releaseRoot   = "https://github.com/greppleai/grepple/releases"
	metadataLimit = 1 << 20
	archiveLimit  = 128 << 20
)

// Args contains update command arguments.
type Args struct{}

type updater struct {
	client      *http.Client
	apiURL      string
	releaseRoot string
}

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// Execute checks for a newer stable GitHub release and replaces the running CLI.
func Execute(application cliruntime.Context, _ *Args, current string) error {
	client := &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 5 || req.URL.Scheme != "https" {
				return fmt.Errorf("unexpected GitHub release redirect")
			}
			return nil
		},
	}
	u := updater{client: client, apiURL: latestRelease, releaseRoot: releaseRoot}
	return u.run(context.Background(), current, runtime.GOOS, runtime.GOARCH, os.Executable, application.Stdout())
}

func (u updater) run(ctx context.Context, current, goos, goarch string, executable func() (string, error), output io.Writer) error {
	if (goos != "linux" && goos != "darwin") || (goarch != "amd64" && goarch != "arm64") {
		return fmt.Errorf("self-update is unsupported on %s/%s; download a new binary from %s", goos, goarch, releaseRoot)
	}
	installed := "v" + strings.TrimPrefix(current, "v")
	if !stableVersion(installed) {
		return fmt.Errorf("cannot self-update build %q; install a stable release from %s", current, releaseRoot)
	}
	tag, err := u.latestTag(ctx)
	if err != nil {
		return err
	}
	if semver.Compare(tag, installed) <= 0 {
		_, err := fmt.Fprintf(output, "Grepple %s is up to date (latest release: %s).\n", installed, tag)
		return err
	}

	asset := fmt.Sprintf("grepple_%s_%s_%s.tar.gz", strings.TrimPrefix(tag, "v"), goos, goarch)
	downloadRoot := u.releaseRoot + "/download/" + tag + "/"
	manifest, err := u.metadata(ctx, downloadRoot+"checksums.txt")
	if err != nil {
		return fmt.Errorf("fetch release checksums: %w", err)
	}
	expected, err := archiveChecksum(string(manifest), asset)
	if err != nil {
		return err
	}
	path, err := executable()
	if err != nil {
		return fmt.Errorf("locate running Grepple executable: %w", err)
	}
	if err := u.install(ctx, path, downloadRoot+asset, expected); err != nil {
		return fmt.Errorf("install Grepple %s: %w", tag, err)
	}
	_, err = fmt.Fprintf(output, "Updated Grepple from %s to %s.\n", installed, tag)
	return err
}

func stableVersion(tag string) bool {
	return semver.IsValid(tag) && semver.Canonical(tag) == tag && semver.Prerelease(tag) == ""
}

func (u updater) latestTag(ctx context.Context) (string, error) {
	data, err := u.metadata(ctx, u.apiURL)
	if err != nil {
		return "", fmt.Errorf("check latest GitHub release: %w", err)
	}
	var latest release
	if err := json.Unmarshal(data, &latest); err != nil {
		return "", fmt.Errorf("decode latest GitHub release: %w", err)
	}
	if latest.Draft || latest.Prerelease || !stableVersion(latest.Tag) {
		return "", fmt.Errorf("unexpected stable GitHub release tag %q", latest.Tag)
	}
	return latest.Tag, nil
}

func (u updater) fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if url == u.apiURL {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	response, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		_ = response.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, response.Status)
	}
	return response.Body, nil
}

func (u updater) metadata(ctx context.Context, url string) ([]byte, error) {
	body, err := u.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, metadataLimit+1))
	if len(data) > metadataLimit {
		return nil, fmt.Errorf("release metadata exceeds size limit")
	}
	return data, err
}

func archiveChecksum(manifest, asset string) ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	found := false
	for line := range strings.SplitSeq(manifest, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != asset {
			continue
		}
		if found || len(fields[0]) != hex.EncodedLen(len(digest)) {
			return digest, fmt.Errorf("invalid or duplicate checksum for %s", asset)
		}
		if _, err := hex.Decode(digest[:], []byte(fields[0])); err != nil {
			return digest, fmt.Errorf("invalid checksum for %s: %w", asset, err)
		}
		found = true
	}
	if !found {
		return digest, fmt.Errorf("missing checksum for %s", asset)
	}
	return digest, nil
}

func (u updater) install(ctx context.Context, path, url string, expected [sha256.Size]byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	original, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !original.Mode().IsRegular() || original.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("%s is not a regular executable", target)
	}
	staged, err := os.CreateTemp(filepath.Dir(target), ".grepple-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	defer staged.Close()
	if err := u.stage(ctx, staged, url, expected); err != nil {
		return err
	}
	if err := staged.Chmod(original.Mode().Perm()); err != nil {
		return err
	}
	if err := staged.Sync(); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	// Detect another install that completed while this download was in flight.
	if info, err := os.Lstat(target); err != nil || !os.SameFile(info, original) {
		return fmt.Errorf("executable changed during update: %s", target)
	}
	return os.Rename(staged.Name(), target)
}

func (u updater) stage(ctx context.Context, dest io.Writer, url string, expected [sha256.Size]byte) error {
	archive, err := os.CreateTemp("", "grepple-release-*")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	if err := u.downloadArchive(ctx, archive, url, expected); err != nil {
		return err
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	return extractExecutable(dest, archive)
}

func (u updater) downloadArchive(ctx context.Context, dest io.Writer, url string, expected [sha256.Size]byte) error {
	body, err := u.fetch(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(dest, hash), io.LimitReader(body, archiveLimit+1))
	if err != nil {
		return err
	}
	if size > archiveLimit {
		return fmt.Errorf("release archive exceeds size limit")
	}
	if [sha256.Size]byte(hash.Sum(nil)) != expected {
		return fmt.Errorf("release archive checksum mismatch")
	}
	return nil
}

func extractExecutable(dest io.Writer, archive io.Reader) error {
	compressed, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer compressed.Close()
	contents := &io.LimitedReader{R: compressed, N: archiveLimit + 1}
	reader := tar.NewReader(contents)
	member, err := reader.Next()
	if err != nil {
		return fmt.Errorf("read release archive: %w", err)
	}
	if member.Name != "grepple" || member.Typeflag != tar.TypeReg || member.Size <= 0 || member.Size > archiveLimit {
		return fmt.Errorf("release archive must contain a single regular grepple executable")
	}
	if _, err := io.Copy(dest, reader); err != nil {
		return err
	}
	if _, err := reader.Next(); err != io.EOF {
		return fmt.Errorf("unexpected release archive contents")
	}
	// Read through the gzip trailer, tolerating tar padding but bounding expansion.
	if _, err := io.Copy(io.Discard, contents); err != nil {
		return err
	}
	if contents.N == 0 {
		return fmt.Errorf("expanded release archive exceeds size limit")
	}
	return nil
}
