package main

// cliauth --update: the binary replaces itself with a release from GitHub.
//
//	cliauth --update            update to the latest release
//	cliauth --update <tag>      install the given release (also an older one), e.g. v0.1.0
//	cliauth --update --check    only say whether there is something newer, change nothing
//
// Rules which hold (the idea and the order of steps come from https://github.com/stopsopa/xx, UPDATE_IMPLEMENTATION.md):
//
//   - All or nothing: after any failure the installed file is exactly what it was before,
//     no half-downloaded or half-replaced binary, no temporary files left behind.
//   - Nothing is trusted until verified: sha256 from the release, then the new binary is really executed
//     and has to report the expected version - all of it before the installed file is touched.
//   - No dependencies: http and sha256 are in the standard library of Go, already linked for the listener.
//   - Testable offline: the place releases come from can be replaced with a local directory (CLIAUTH_RELEASES).
//
// What a release has to contain (bash/dist.sh, .github/workflows/ci.yml):
//
//	cliauth-darwin-arm64  cliauth-darwin-x64  cliauth-linux-x64  cliauth-linux-arm64     bare binaries
//	SHA256SUMS.txt                                                                    lines "<sha256>  <file name>"
//
// Layout of the place with releases, the same for the url and for a local directory:
//
//	latest tag             url: <releases>/latest REDIRECTS to <releases>/tag/<tag>  (no api, no token, no json)
//	                       directory: file <releases>/latest containing the tag
//	a file of a release    <releases>/download/<tag>/<file>
//
// Limit of the checksum: it comes from the same release as the binary, so it protects against a broken
// or truncated download, not against somebody who controls the release.
//
// Only the binary is updated. The landing page (cliauth-web.tar.gz) is deployed separately, see README.md.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// where the releases are, replaced with env var CLIAUTH_RELEASES (url or local directory)
const defaultReleases = "https://github.com/stopsopa/cliauth/releases"

const updateUsage = `usage:
  cliauth --update            update to the latest release
  cliauth --update <tag>      install the given release (also an older one), e.g. v0.1.0
  cliauth --update --check    only say whether there is something newer, change nothing`

// Replaced in tests: path of the running binary, and whether the question can be asked.
var (
	executablePath = os.Executable
	isTerminal     = func(stdin io.Reader) bool {
		file, ok := stdin.(*os.File)

		if !ok {
			return false
		}

		info, err := file.Stat()

		if err != nil || info.Mode()&os.ModeCharDevice == 0 {
			return false
		}

		// /dev/null is a character device too, and it is what a process started without stdin gets
		if null, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, null) {
			return false
		}

		return true
	}
)

// asset is the name of the file of a release for the platform this binary was built for.
// Decided at compile time (GOOS and GOARCH are constants): the running binary is the best proof of what
// works on this machine. Empty: there are no released binaries for this platform.
// The names are a contract with bash/dist.sh.
func asset() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "darwin/arm64":
		return "cliauth-darwin-arm64"
	case "darwin/amd64":
		return "cliauth-darwin-x64"
	case "linux/amd64":
		return "cliauth-linux-x64"
	case "linux/arm64":
		return "cliauth-linux-arm64"
	}

	return ""
}

// validTag: the tag ends up in urls and paths, also when the user typed it.
// Letters, digits, . - _ only, not starting with . or -, at most 64 characters.
func validTag(tag string) bool {
	if tag == "" || len(tag) > 64 || tag[0] == '.' || tag[0] == '-' {
		return false
	}

	for _, c := range []byte(tag) {
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')

		isDigit := c >= '0' && c <= '9'

		if !isLetter && !isDigit && c != '.' && c != '-' && c != '_' {
			return false
		}
	}

	return true
}

// tagFromRedirect: "https://github.com/o/r/releases/tag/v0.1.0" -> "v0.1.0"
// A repository without any release redirects to ".../releases" (no "/tag/"): not found.
func tagFromRedirect(location string) (string, bool) {
	location = strings.TrimSpace(location)

	index := strings.LastIndex(location, "/tag/")

	if index == -1 {
		return "", false
	}

	tag := location[index+len("/tag/"):]

	if cut := strings.IndexAny(tag, "?#/"); cut != -1 {
		tag = tag[:cut]
	}

	return tag, validTag(tag)
}

// checksumFor finds the sha256 of one file in the content of SHA256SUMS.txt:
// lines "<sha256>  <file name>", the name with an optional leading "*". Returned in lower case.
// A missing or damaged line is an error, never "skip the verification".
func checksumFor(sums string, name string) (string, error) {
	for _, line := range strings.Split(sums, "\n") {
		parts := strings.Fields(line)

		if len(parts) != 2 || strings.TrimPrefix(parts[1], "*") != name {
			continue
		}

		hash := strings.ToLower(parts[0])

		if _, err := hex.DecodeString(hash); err != nil || len(hash) != 64 {
			return "", fmt.Errorf("SHA256SUMS.txt: the checksum of >%s< is not sha256: >%s<", name, parts[0])
		}

		return hash, nil
	}

	return "", fmt.Errorf("SHA256SUMS.txt has no checksum of >%s<", name)
}

// releases is the place the releases come from: a url or a local directory, the same layout in both.
type releases struct {
	base  string
	local bool
}

// newReleases: env var CLIAUTH_RELEASES, empty = GitHub. Leading "~/" is the home directory, trailing "/" is removed.
func newReleases(getenv func(string) string) releases {
	base := strings.TrimSpace(getenv("CLIAUTH_RELEASES"))

	if base == "" {
		base = defaultReleases
	}

	if strings.HasPrefix(base, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, base[2:])
		}
	}

	if len(base) > 1 {
		base = strings.TrimRight(base, "/")
	}

	return releases{
		base:  base,
		local: !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://"),
	}
}

func httpClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// latest tag: the target of the redirect of <releases>/latest (the redirect is not followed),
// or the content of the file <releases>/latest of a local directory.
func (r releases) latest() (string, error) {
	hint := "can't find out the latest release (no network? no release published yet?)"

	if r.local {
		content, err := os.ReadFile(filepath.Join(r.base, "latest"))

		if err != nil {
			return "", fmt.Errorf("%s: %w", hint, err)
		}

		tag := strings.TrimSpace(string(content))

		if !validTag(tag) {
			return "", fmt.Errorf("%s: file >%s< contains >%s<, which is not a tag", hint, filepath.Join(r.base, "latest"), tag)
		}

		return tag, nil
	}

	client := httpClient(30 * time.Second)

	// the redirect is only read (where it points), not followed
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	address := r.base + "/latest"

	res, err := client.Get(address)

	if err != nil {
		return "", fmt.Errorf("%s: %w", hint, err)
	}

	defer res.Body.Close()

	location := res.Header.Get("Location")

	tag, found := tagFromRedirect(location)

	if !found {
		return "", fmt.Errorf("%s: >%s< answered with status %d and redirect to >%s<, expected a redirect to .../tag/<tag>", hint, address, res.StatusCode, location)
	}

	return tag, nil
}

// where one file of a release is, for messages and for downloading
func (r releases) address(tag string, name string) string {
	if r.local {
		return filepath.Join(r.base, "download", tag, name)
	}

	return r.base + "/download/" + tag + "/" + name
}

// file downloads (or reads) one file of a release. Empty content and everything except status 200 is an error:
// a page "not found" must never be taken for the file.
func (r releases) file(tag string, name string) ([]byte, error) {
	address := r.address(tag, name)

	var content []byte

	if r.local {
		var err error

		content, err = os.ReadFile(address)

		if err != nil {
			return nil, fmt.Errorf("can't read >%s<: %w", address, err)
		}
	} else {
		res, err := httpClient(10 * time.Minute).Get(address)

		if err != nil {
			return nil, fmt.Errorf("can't download >%s<: %w", address, err)
		}

		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("can't download >%s<: status %d (does this release exist?)", address, res.StatusCode)
		}

		content, err = io.ReadAll(res.Body)

		if err != nil {
			return nil, fmt.Errorf("can't download >%s<: %w", address, err)
		}
	}

	if len(content) == 0 {
		return nil, fmt.Errorf(">%s< is empty", address)
	}

	return content, nil
}

// reportedVersion runs "<binary> --version" and returns what it printed. It is the proof that the file
// really works on this machine (right architecture, not a broken build) - a checksum can't prove that.
func reportedVersion(binary string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)

	defer cancel()

	cmd := exec.CommandContext(ctx, binary, "--version")

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	output, err := cmd.Output()

	if err != nil {
		return "", fmt.Errorf("%w %s", err, strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(string(output)), nil
}

// the binary has to run and report exactly the expected tag
func testBinary(binary string, tag string) error {
	got, err := reportedVersion(binary)

	if err != nil {
		return fmt.Errorf(">%s --version< failed: %v", binary, err)
	}

	if got != tag {
		return fmt.Errorf(">%s --version< printed >%s<, expected >%s<", binary, got, tag)
	}

	return nil
}

func copyFile(from string, to string, mode os.FileMode) error {
	content, err := os.ReadFile(from)

	if err != nil {
		return err
	}

	if err := os.WriteFile(to, content, mode); err != nil {
		return err
	}

	// WriteFile applies umask, the mode has to be exact
	return os.Chmod(to, mode)
}

// install replaces the installed binary with the one of the release. The order is the whole point:
//
//  1. download SHA256SUMS.txt, then the binary -> <installed>.new-<pid>
//  2. its sha256 has to be the one from SHA256SUMS.txt
//  3. run it: "--version" has to print the tag
//     -- until here nothing installed was touched --
//  4. copy installed -> <installed>.old-<pid>
//  5. rename new -> installed
//  6. run the installed one, the same check. On failure: rename old -> installed
//  7. always, success or failure: remove new and old
//
// Temporary files are next to the installed one, not in /tmp: rename is atomic only inside one filesystem
// (and it proves up front that the directory is writable). The installed file is never written into:
// overwriting a running executable fails on Linux ("Text file busy") and gets the process killed on macOS,
// rename only swaps the directory entry. <pid> in the names: two updates at once don't share files.
func install(installed string, tag string, name string, from releases, stdout io.Writer) error {
	fresh := fmt.Sprintf("%s.new-%d", installed, os.Getpid())

	old := fmt.Sprintf("%s.old-%d", installed, os.Getpid())

	// 7. whatever happens below
	defer os.Remove(fresh)

	defer os.Remove(old)

	return replace(installed, fresh, old, tag, name, from, stdout)
}

func replace(installed string, fresh string, old string, tag string, name string, from releases, stdout io.Writer) error {
	info, err := os.Stat(installed)

	if err != nil {
		return fmt.Errorf("can't read the installed file >%s<: %w", installed, err)
	}

	// 1.
	fmt.Fprintf(stdout, "downloading %s\n", from.address(tag, "SHA256SUMS.txt"))

	sums, err := from.file(tag, "SHA256SUMS.txt")

	if err != nil {
		return err
	}

	expected, err := checksumFor(string(sums), name)

	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "downloading %s\n", from.address(tag, name))

	content, err := from.file(tag, name)

	if err != nil {
		return err
	}

	if err := os.WriteFile(fresh, content, 0o755); err != nil {
		return fmt.Errorf("can't write >%s< (the directory of the installed file has to be writable for the update): %w", fresh, err)
	}

	if err := os.Chmod(fresh, 0o755); err != nil {
		return fmt.Errorf("can't make >%s< executable: %w", fresh, err)
	}

	// 2. of the file as it is on the disk, not of what is in the memory
	written, err := os.ReadFile(fresh)

	if err != nil {
		return fmt.Errorf("can't read >%s< back: %w", fresh, err)
	}

	sum := sha256.Sum256(written)

	if got := hex.EncodeToString(sum[:]); got != expected {
		return fmt.Errorf("checksum of the downloaded >%s< doesn't match SHA256SUMS.txt: got >%s< expected >%s<", name, got, expected)
	}

	fmt.Fprintf(stdout, "checksum ok: %s  %s\n", expected, name)

	// 3.
	if err := testBinary(fresh, tag); err != nil {
		return fmt.Errorf("the downloaded binary doesn't work here, nothing was changed: %w", err)
	}

	fmt.Fprintf(stdout, "test ok: the downloaded binary runs and reports %s\n", tag)

	// 4.
	if err := copyFile(installed, old, info.Mode().Perm()); err != nil {
		return fmt.Errorf("can't keep a copy of the installed file as >%s<, nothing was changed: %w", old, err)
	}

	// 5.
	if err := os.Rename(fresh, installed); err != nil {
		return fmt.Errorf("can't replace >%s<, nothing was changed: %w", installed, err)
	}

	// 6.
	if err := testBinary(installed, tag); err != nil {
		if restoreErr := os.Rename(old, installed); restoreErr != nil {
			return fmt.Errorf("THE INSTALLED FILE >%s< IS BROKEN AND COULD NOT BE RESTORED (%v). Install it by hand from %s - the reason: %w", installed, restoreErr, from.base, err)
		}

		return fmt.Errorf("the new binary failed after it was installed, the previous one was restored: %w", err)
	}

	fmt.Fprintf(stdout, "test ok: %s reports %s\n", installed, tag)

	return nil
}

// runUpdate: everything after "--update" in the command line. Returns the exit code.
// Progress goes to stdout (this command prints no values), errors to stderr.
func runUpdate(argv []string, stdin io.Reader, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	check := false

	requested := ""

	switch {
	case len(argv) == 0:
	case len(argv) == 1 && argv[0] == "--check":
		check = true
	case len(argv) == 1 && validTag(argv[0]):
		requested = argv[0]
	default:
		return fail(stderr, fmt.Errorf("--update: unexpected arguments >%s<\n%s", strings.Join(argv, " "), updateUsage))
	}

	if version == "dev" {
		return fail(stderr, errors.New("--update: this binary is a local build (version: dev), not a release - there is nothing to compare it with. Install a release: https://github.com/stopsopa/cliauth#install"))
	}

	name := asset()

	if name == "" {
		return fail(stderr, fmt.Errorf("--update: there are no released binaries for this platform (%s/%s)", runtime.GOOS, runtime.GOARCH))
	}

	from := newReleases(getenv)

	tag := requested

	label := "requested"

	if tag == "" {
		label = "latest"

		latest, err := from.latest()

		if err != nil {
			return fail(stderr, fmt.Errorf("--update: %w", err))
		}

		tag = latest
	}

	fmt.Fprintf(stdout, "releases:  %s\n", from.base)

	fmt.Fprintf(stdout, "installed: %s\n", version)

	fmt.Fprintf(stdout, "%s: %s%s\n", label, strings.Repeat(" ", len("installed")-len(label)), tag)

	// equality only, not "newer than": that is what makes installing an older release possible
	if tag == version {
		fmt.Fprintln(stdout, "cliauth is up to date")

		return 0
	}

	if check {
		fmt.Fprintf(stdout, "to install it: cliauth --update          (or: cliauth --update %s)\n", tag)

		return 0
	}

	// the real file: the tool might be started through a symlink
	installed, err := executablePath()

	if err == nil {
		installed, err = filepath.EvalSymlinks(installed)
	}

	if err != nil {
		return fail(stderr, fmt.Errorf("--update: can't find the file of this binary: %w", err))
	}

	fmt.Fprintf(stdout, "files to replace:\n  %s\n", installed)

	if getenv("CLIAUTH_CONFIRM") != "false" {
		if !isTerminal(stdin) {
			return fail(stderr, errors.New("--update: can't ask for the confirmation, stdin is not a terminal. Nothing was changed. To update without the question: CLIAUTH_CONFIRM=false cliauth --update"))
		}

		fmt.Fprintf(stdout, "Replace it with %s? [Y/n]: ", tag)

		answer, err := bufio.NewReader(stdin).ReadString('\n')

		// end of the input (Ctrl+D) without any answer is not "Enter"
		if err != nil && strings.TrimSpace(answer) == "" {
			fmt.Fprintln(stdout, "")

			return fail(stderr, errors.New("--update: no answer, nothing was changed"))
		}

		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "" && answer != "y" && answer != "yes" {
			fmt.Fprintln(stdout, "nothing was changed")

			return 0
		}
	}

	if err := install(installed, tag, name, from, stdout); err != nil {
		return fail(stderr, fmt.Errorf("--update: %w", err))
	}

	fmt.Fprintf(stdout, "cliauth updated: %s -> %s\n", version, tag)

	return 0
}
