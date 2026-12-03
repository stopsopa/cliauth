package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestValidTag(t *testing.T) {
	for _, tag := range []string{"v0.1.0", "v10.20.30", "1.2.3", "v1.0.0-rc.1", "v1_2"} {
		if !validTag(tag) {
			t.Errorf(">%s< should be a valid tag", tag)
		}
	}

	for _, tag := range []string{"", "--check", "../v1", "..", ".v1", "v1 0", "v1/0", "v1?x", strings.Repeat("v", 65)} {
		if validTag(tag) {
			t.Errorf(">%s< should NOT be a valid tag", tag)
		}
	}
}

func TestTagFromRedirect(t *testing.T) {
	cases := []struct {
		location, tag string
		found         bool
	}{
		{"https://github.com/stopsopa/cliauth/releases/tag/v0.1.0", "v0.1.0", true},
		{" https://github.com/stopsopa/cliauth/releases/tag/v0.1.0?a=b \n", "v0.1.0", true},
		{"https://github.com/stopsopa/cliauth/releases/tag/v0.1.0#x", "v0.1.0", true},
		// a repository without any release
		{"https://github.com/stopsopa/cliauth/releases", "", false},
		{"https://github.com/stopsopa/cliauth/releases/tag/", "", false},
		{"https://github.com/stopsopa/cliauth/releases/tag/..", "..", false},
		{"", "", false},
	}

	for _, c := range cases {
		tag, found := tagFromRedirect(c.location)

		if tag != c.tag || found != c.found {
			t.Errorf(">%s<: got >%s< %v, want >%s< %v", c.location, tag, found, c.tag, c.found)
		}
	}
}

func TestChecksumFor(t *testing.T) {
	hash := strings.Repeat("ab", 32)

	sums := strings.ToUpper(hash) + "  cliauth-linux-x64\n" +
		hash + " *cliauth-darwin-arm64\n" +
		"abcd  cliauth-linux-arm64\n" +
		"\n" +
		"garbage line with more words\n"

	// upper case hash is returned in lower case
	if got, err := checksumFor(sums, "cliauth-linux-x64"); err != nil || got != hash {
		t.Errorf("upper case: got >%s< %v", got, err)
	}

	// name with the star of the binary mode
	if got, err := checksumFor(sums, "cliauth-darwin-arm64"); err != nil || got != hash {
		t.Errorf("*name: got >%s< %v", got, err)
	}

	if _, err := checksumFor(sums, "cliauth-linux-arm64"); err == nil || !strings.Contains(err.Error(), "is not sha256") {
		t.Errorf("too short hash: got %v", err)
	}

	if _, err := checksumFor(sums, "cliauth-windows-x64"); err == nil || !strings.Contains(err.Error(), "has no checksum") {
		t.Errorf("unknown name: got %v", err)
	}
}

func TestNewReleases(t *testing.T) {
	if got := newReleases(env(nil)); got.base != defaultReleases || got.local {
		t.Errorf("default: got %+v", got)
	}

	if got := newReleases(env(map[string]string{"CLIAUTH_RELEASES": " https://example.com/releases// "})); got.base != "https://example.com/releases" || got.local {
		t.Errorf("url: got %+v", got)
	}

	if got := newReleases(env(map[string]string{"CLIAUTH_RELEASES": "/tmp/releases/"})); got.base != "/tmp/releases" || !got.local {
		t.Errorf("directory: got %+v", got)
	}

	home, _ := os.UserHomeDir()

	if got := newReleases(env(map[string]string{"CLIAUTH_RELEASES": "~/releases"})); got.base != filepath.Join(home, "releases") || !got.local {
		t.Errorf("home: got %+v", got)
	}

	if got := (releases{base: "/r", local: true}).address("v1", "f"); got != filepath.Join("/r", "download", "v1", "f") {
		t.Errorf("address local: got >%s<", got)
	}

	if got := (releases{base: "https://e.com/r"}).address("v1", "f"); got != "https://e.com/r/download/v1/f" {
		t.Errorf("address url: got >%s<", got)
	}
}

// ---- end to end: two real binaries with real versions, releases faked in a local directory ----

const (
	older = "v9.9.8"
	newer = "v9.9.9"
)

var (
	buildOnce sync.Once
	buildDir  string
	buildErr  error
)

// Builds this program twice, with the versions "older" and "newer" (a "dev" build refuses to update).
// Once for all tests. Returns the directory with the files named after the versions.
func builtBinaries(t *testing.T) string {
	t.Helper()

	if asset() == "" {
		t.Skip("no released binaries for this platform, nothing to update")
	}

	buildOnce.Do(func() {
		buildDir, buildErr = os.MkdirTemp("", "cliauth-update-test-")

		if buildErr != nil {
			return
		}

		for _, tag := range []string{older, newer} {
			cmd := exec.Command("go", "build", "-ldflags", "-X main.version="+tag, "-o", filepath.Join(buildDir, tag), ".")

			if output, err := cmd.CombinedOutput(); err != nil {
				buildErr = fmt.Errorf("go build %s: %v %s", tag, err, output)

				return
			}
		}
	})

	if buildErr != nil {
		t.Fatal(buildErr)
	}

	return buildDir
}

func TestMain(m *testing.M) {
	code := m.Run()

	if buildDir != "" {
		os.RemoveAll(buildDir)
	}

	os.Exit(code)
}

func read(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	return content
}

func write(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

func sumLine(content []byte, name string) []byte {
	sum := sha256.Sum256(content)

	return []byte(hex.EncodeToString(sum[:]) + "  " + name + "\n")
}

// One release in the directory with releases: the binary of this platform + SHA256SUMS.txt for it.
func release(t *testing.T, dir string, tag string, binary []byte) {
	t.Helper()

	write(t, filepath.Join(dir, "download", tag, asset()), binary, 0o644)

	write(t, filepath.Join(dir, "download", tag, "SHA256SUMS.txt"), sumLine(binary, asset()), 0o644)
}

// Own temporary directory for each test: releases/ (latest = newer, both releases) and
// bin/cliauth - the "installed" copy of given version.
func sandbox(t *testing.T, installedVersion string) (string, string) {
	t.Helper()

	built := builtBinaries(t)

	dir := t.TempDir()

	releasesDir := filepath.Join(dir, "releases")

	write(t, filepath.Join(releasesDir, "latest"), []byte(newer+"\n"), 0o644)

	release(t, releasesDir, older, read(t, filepath.Join(built, older)))

	release(t, releasesDir, newer, read(t, filepath.Join(built, newer)))

	installed := filepath.Join(dir, "bin", "cliauth")

	write(t, installed, read(t, filepath.Join(built, installedVersion)), 0o755)

	return installed, releasesDir
}

// Runs the installed binary. Returns exit code, stdout, stderr.
func update(t *testing.T, installed string, source string, confirm string, args ...string) (int, string, string) {
	t.Helper()

	cmd := exec.Command(installed, append([]string{"--update"}, args...)...)

	cmd.Env = append(os.Environ(), "CLIAUTH_RELEASES="+source, "CLIAUTH_CONFIRM="+confirm)

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout

	cmd.Stderr = &stderr

	err := cmd.Run()

	code := 0

	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}

	return code, stdout.String(), stderr.String()
}

// The installed file is byte for byte the binary of given version and no temporary files are left next to it.
func assertInstalled(t *testing.T, installed string, expectedVersion string) {
	t.Helper()

	if !bytes.Equal(read(t, installed), read(t, filepath.Join(builtBinaries(t), expectedVersion))) {
		t.Errorf("the installed file is not the binary of %s", expectedVersion)
	}

	entries, err := os.ReadDir(filepath.Dir(installed))

	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if entry.Name() != filepath.Base(installed) {
			t.Errorf("file left behind next to the installed one: >%s<", entry.Name())
		}
	}

	if got, err := reportedVersion(installed); err != nil || got != expectedVersion {
		t.Errorf("the installed file reports >%s< (%v), expected >%s<", got, err, expectedVersion)
	}
}

func TestUpdateCheckChangesNothing(t *testing.T) {
	installed, source := sandbox(t, older)

	code, stdout, stderr := update(t, installed, source, "false", "--check")

	if code != 0 || !strings.Contains(stdout, "installed: "+older) || !strings.Contains(stdout, "latest:    "+newer) || !strings.Contains(stdout, "to install it: cliauth --update") {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, older)
}

func TestUpdateToLatest(t *testing.T) {
	installed, source := sandbox(t, older)

	code, stdout, stderr := update(t, installed, source, "false")

	if code != 0 || !strings.Contains(stdout, "checksum ok:") || !strings.Contains(stdout, "cliauth updated: "+older+" -> "+newer) {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, newer)

	// and now it is the latest
	code, stdout, stderr = update(t, installed, source, "false")

	if code != 0 || !strings.Contains(stdout, "cliauth is up to date") {
		t.Errorf("second run: code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, newer)
}

func TestUpdateToOlderTag(t *testing.T) {
	installed, source := sandbox(t, newer)

	code, stdout, stderr := update(t, installed, source, "false", older)

	if code != 0 || !strings.Contains(stdout, "requested: "+older) || !strings.Contains(stdout, "cliauth updated: "+newer+" -> "+older) {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, older)
}

func TestUpdateThroughSymlinkReplacesTheRealFile(t *testing.T) {
	installed, source := sandbox(t, older)

	link := filepath.Join(t.TempDir(), "cliauth")

	if err := os.Symlink(installed, link); err != nil {
		t.Skip("symlinks not available here")
	}

	code, stdout, stderr := update(t, link, source, "false")

	if code != 0 || !strings.Contains(stdout, "cliauth updated:") {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, newer)

	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the symlink is not a symlink any more")
	}
}

func TestUpdateRefusedChangesNothing(t *testing.T) {
	cases := []struct {
		name string
		// changes the release "newer" in the directory with releases
		spoil func(t *testing.T, source string)
		args  []string
		want  string
	}{
		{
			"file doesn't match SHA256SUMS.txt",
			func(t *testing.T, source string) {
				write(t, filepath.Join(source, "download", newer, asset()), []byte("truncated download"), 0o644)
			},
			nil,
			"doesn't match SHA256SUMS.txt",
		},
		{
			"checksum fine, but the binary reports another version",
			func(t *testing.T, source string) {
				release(t, source, newer, read(t, filepath.Join(builtBinaries(t), older)))
			},
			nil,
			"the downloaded binary doesn't work here",
		},
		{
			"checksum fine, but the file is not a program",
			func(t *testing.T, source string) {
				release(t, source, newer, []byte("this is not a binary"))
			},
			nil,
			"the downloaded binary doesn't work here",
		},
		{
			"no line for this platform in SHA256SUMS.txt",
			func(t *testing.T, source string) {
				write(t, filepath.Join(source, "download", newer, "SHA256SUMS.txt"), []byte(strings.Repeat("a", 64)+"  cliauth-other\n"), 0o644)
			},
			nil,
			"has no checksum",
		},
		{
			"tag which doesn't exist",
			func(t *testing.T, source string) {},
			[]string{"v1.2.3"},
			"can't read",
		},
		{
			"no latest release",
			func(t *testing.T, source string) {
				os.Remove(filepath.Join(source, "latest"))
			},
			nil,
			"can't find out the latest release",
		},
		{
			"wrong arguments",
			func(t *testing.T, source string) {},
			[]string{"../v1"},
			"unexpected arguments",
		},
		{
			"two arguments",
			func(t *testing.T, source string) {},
			[]string{newer, "--check"},
			"unexpected arguments",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			installed, source := sandbox(t, older)

			c.spoil(t, source)

			code, stdout, stderr := update(t, installed, source, "false", c.args...)

			if code != 1 || !strings.Contains(stderr, "cliauth error: --update:") || !strings.Contains(stderr, c.want) {
				t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
			}

			assertInstalled(t, installed, older)
		})
	}
}

func TestUpdateWithoutTerminalAndWithoutConfirmFalse(t *testing.T) {
	installed, source := sandbox(t, older)

	// stdin of the process is not a terminal here, and CLIAUTH_CONFIRM is not "false"
	code, stdout, stderr := update(t, installed, source, "")

	if code != 1 || !strings.Contains(stderr, "CLIAUTH_CONFIRM=false") {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, older)
}

// The question itself needs a terminal, so here the update runs inside of the test process:
// version, path of the binary and "is it a terminal" are replaced.
func TestUpdateAnswers(t *testing.T) {
	previousVersion, previousPath, previousTerminal := version, executablePath, isTerminal

	defer func() {
		version, executablePath, isTerminal = previousVersion, previousPath, previousTerminal
	}()

	for answer, expected := range map[string]string{"n\n": older, "no\n": older, "whatever\n": older, "\n": newer, "y\n": newer, "YES\n": newer} {
		installed, source := sandbox(t, older)

		version = older

		executablePath = func() (string, error) { return installed, nil }

		isTerminal = func(io.Reader) bool { return true }

		var stdout, stderr bytes.Buffer

		code := run([]string{"--update"}, strings.NewReader(answer), &stdout, &stderr, env(map[string]string{"CLIAUTH_RELEASES": source}))

		if code != 0 || !strings.Contains(stdout.String(), "Replace it with "+newer+"? [Y/n]: ") {
			t.Errorf("answer >%s<: code %d stdout >%s< stderr >%s<", answer, code, stdout.String(), stderr.String())
		}

		if expected == older && !strings.Contains(stdout.String(), "nothing was changed") {
			t.Errorf("answer >%s<: stdout >%s<", answer, stdout.String())
		}

		assertInstalled(t, installed, expected)
	}

	// end of the input without an answer is not Enter
	installed, source := sandbox(t, older)

	executablePath = func() (string, error) { return installed, nil }

	var stdout, stderr bytes.Buffer

	code := run([]string{"--update"}, strings.NewReader(""), &stdout, &stderr, env(map[string]string{"CLIAUTH_RELEASES": source}))

	if code != 1 || !strings.Contains(stderr.String(), "no answer, nothing was changed") {
		t.Errorf("no answer: code %d stdout >%s< stderr >%s<", code, stdout.String(), stderr.String())
	}

	assertInstalled(t, installed, older)
}

func TestUpdateDevBuildRefuses(t *testing.T) {
	var stdout, stderr bytes.Buffer

	// the test binary itself is a "dev" build
	code := run([]string{"--update"}, strings.NewReader(""), &stdout, &stderr, env(nil))

	if code != 1 || !strings.Contains(stderr.String(), "local build (version: dev)") || stdout.String() != "" {
		t.Errorf("code %d stdout >%s< stderr >%s<", code, stdout.String(), stderr.String())
	}
}

// The network path: the same releases served over http the way GitHub does it -
// <releases>/latest redirects to <releases>/tag/<tag>, files are under <releases>/download/<tag>/<file>.
func TestUpdateOverHTTP(t *testing.T) {
	installed, source := sandbox(t, older)

	latest := newer

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/releases/latest" && latest == "":
			// a repository without any release
			http.Redirect(w, r, "/releases", http.StatusFound)
		case r.URL.Path == "/releases/latest":
			http.Redirect(w, r, "/releases/tag/"+latest, http.StatusFound)
		case strings.HasPrefix(r.URL.Path, "/releases/download/"):
			http.ServeFile(w, r, filepath.Join(source, strings.TrimPrefix(r.URL.Path, "/releases/")))
		default:
			http.NotFound(w, r)
		}
	}))

	defer server.Close()

	address := server.URL + "/releases/"

	code, stdout, stderr := update(t, installed, address, "false", "--check")

	if code != 0 || !strings.Contains(stdout, "latest:    "+newer) {
		t.Errorf("--check: code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	// a release which is not there: status 404 is not taken for the file
	code, stdout, stderr = update(t, installed, address, "false", "v1.2.3")

	if code != 1 || !strings.Contains(stderr, "status 404") {
		t.Errorf("missing tag: code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, older)

	code, stdout, stderr = update(t, installed, address, "false")

	if code != 0 || !strings.Contains(stdout, "cliauth updated: "+older+" -> "+newer) {
		t.Errorf("update: code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}

	assertInstalled(t, installed, newer)

	latest = ""

	code, stdout, stderr = update(t, installed, address, "false", "--check")

	if code != 1 || !strings.Contains(stderr, "can't find out the latest release") {
		t.Errorf("no release: code %d stdout >%s< stderr >%s<", code, stdout, stderr)
	}
}
