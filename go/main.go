// cliauth - delivers values typed (or autofilled by a password manager extension like Bitwarden)
// in the browser to the stdout of this process.
//
// Reason: to reuse the browser integration of the password manager from cli scripts, without any backend -
// the landing page is just a static html file (web/auth.html, deployed anywhere).
// Go port of bash/auth (auth.sh + auth.ts) of https://github.com/stopsopa/stopsopa.github.io
// as one binary without dependencies. Full description: README.md
//
// Steps (browser mode):
//  1. start temporary http listener on 127.0.0.1 (server.go)
//  2. open the browser on <page>#<port>.<state>.<fields>
//  3. the page sends the values to the listener
//  4. print them to stdout (output.go), exit 0
//
// Terminal mode (CLIAUTH_NO_BROWSER=true): no listener, no browser, the values are asked
// in the terminal (terminal.go).
//
// Files:
//
//	main.go      this file: wiring of everything, "cliauth --get"
//	args.go      arguments of the command line
//	url.go       url of the landing page from CLIAUTH_SCHEMA, CLIAUTH_HOSTNAME, CLIAUTH_PORT, CLIAUTH_PATH
//	server.go    the listener and opening of the browser
//	terminal.go  terminal mode
//	output.go    formats of stdout
//	update.go    "cliauth --update": the binary replaces itself with a release from GitHub
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// version of the binary, replaced during the build: -ldflags "-X main.version=v1.2.3" (see compile.sh)
var version = "dev"

const usage = `cliauth - values from the password manager in the browser delivered to a cli script

Homepage: https://github.com/stopsopa/cliauth

Usage:
  cliauth "<suffix>" [--browser <name>] [--html] [--timeout <sec>] [--port <port>]
                     [--json <field> ... | [--export] --map <field> <ENV> ...]
  cliauth --get <field>        (json from stdin, prints the value of the field)
  cliauth --update             update this binary to the latest release (asks before replacing it)
  cliauth --update <tag>       install the given release, also an older one, e.g. v0.1.0
  cliauth --update --check     only say whether there is something newer
  cliauth --version
  cliauth --help

  <suffix>   required, what goes after /auth.html of the landing page: query and/or hash,
             it has to start with ? or #. Convention: "?p=<project>&s=<script>"

Output (stdout, everything else goes to stderr):
  (default)                    one field "password", printed as it is
  --json <field> ...           one line of json: {"<field>":"<value>",...}
  --map <field> <ENV> ...      lines ENV='value'
  --export --map ...           lines export ENV='value' - for eval in the calling shell

Options:
  --html             read html from stdin and show it on the page above the fields
  --browser <name>   particular browser (macOS: application name or path of *.app, other: binary)
  --timeout <sec>    give up after that many seconds, default 120
  --port <port>      port of the listener on 127.0.0.1, default: free port picked by the system

Env vars:
  CLIAUTH_SCHEMA       required, http or https          \
  CLIAUTH_HOSTNAME     required                          \  where web/auth.html is deployed:
  CLIAUTH_PORT         optional, digits                  /  <schema>://<hostname>[:<port>][<path>]/auth.html
  CLIAUTH_PATH         optional, directory: /cliauth    /
  CLIAUTH_NO_BROWSER   "true": terminal mode - no listener, no browser, the values are asked in the terminal
  CLIAUTH_JSON         "true", only in terminal mode: the terminal asks once, for the json with all values
                       copied from the page (values encoded with base64), instead of field by field

Env vars of --update:
  CLIAUTH_CONFIRM      "false": don't ask before replacing the binary
  CLIAUTH_RELEASES     where the releases are: url or local directory,
                       default https://github.com/stopsopa/cliauth/releases

Examples:
  PASSWORD="$(cliauth "?p=github.com/me/project&s=deploy.sh")" || exit 1

  JSON_STDOUT="$(cliauth "?p=github.com/me/project&s=deploy.sh" --json username password)" || exit 1
  USERNAME="$(cliauth --get username <<< "${JSON_STDOUT}")"

  CLIAUTH_EXPORTS="$(cliauth "?p=github.com/me/project&s=deploy.sh" --export --map username MY_USER password MY_PASS)" || exit 1
  eval "${CLIAUTH_EXPORTS}"

More (html above the form, generator of snippets): https://github.com/stopsopa/cliauth

Exit codes: 0 - values printed, 1 - error, timeout or cancelled
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv))
}

// prints the error in the format common for the whole tool and returns the exit code for it
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "cliauth error: %v\n", err)

	return 1
}

// Whole program with everything from outside (arguments, streams, env vars) passed in. Returns the exit code.
func run(argv []string, stdin io.Reader, stdout io.Writer, stderr io.Writer, getenv func(string) string) int {
	if len(argv) > 0 && argv[0] == "--get" {
		return runGet(argv[1:], stdin, stdout, stderr)
	}

	if len(argv) > 0 && argv[0] == "--update" {
		return runUpdate(argv[1:], stdin, stdout, stderr, getenv)
	}

	a, err := parseArgs(argv)

	if err != nil {
		return fail(stderr, fmt.Errorf("%w (see: cliauth --help)", err))
	}

	if a.Help {
		fmt.Fprint(stdout, usage)

		return 0
	}

	if a.Version {
		fmt.Fprintln(stdout, version)

		return 0
	}

	// origin: <schema>://<host>[:<port>], base: origin + directory of auth.html (CLIAUTH_PATH)
	origin, err := baseURL(getenv)

	if err != nil {
		return fail(stderr, err)
	}

	path, err := pagePath(getenv)

	if err != nil {
		return fail(stderr, err)
	}

	base := origin + path

	// printed in every mode: the page to open by hand, the login item in Bitwarden, the generator
	info := newCallInfo(base, a)

	var values []string

	if getenv("CLIAUTH_NO_BROWSER") == "true" {
		asJSON, jsonErr := jsonMode(getenv)

		if jsonErr != nil {
			return fail(stderr, jsonErr)
		}

		values, err = runTerminal(a, info, asJSON, stderr)
	} else {
		// html to show on the page above the fields - the page fetches it from the listener
		html := ""

		if a.HTML {
			content, readErr := io.ReadAll(stdin)

			if readErr != nil {
				return fail(stderr, fmt.Errorf("can't read html from stdin: %w", readErr))
			}

			html = string(content)
		}

		describe(stderr, info, true)

		values, err = runListener(a, origin, base, html, stderr, func(target string) {
			openBrowser(target, a.Browser, stderr)
		})
	}

	if err != nil {
		return fail(stderr, err)
	}

	fmt.Fprintln(stdout, formatOutput(a, values))

	return 0
}

// cliauth --get <field>: extracts one value from the json printed by --json, to not need jq or node for that.
// The json goes through stdin (not through arguments, to not expose it in the list of processes):
//
//	USERNAME="$(cliauth --get username <<< "${JSON_STDOUT}")"
func runGet(argv []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	if len(argv) != 1 {
		return fail(stderr, fmt.Errorf("--get expects exactly one argument - name of the field, got %d", len(argv)))
	}

	content, err := io.ReadAll(stdin)

	if err != nil {
		return fail(stderr, fmt.Errorf("--get: can't read json from stdin: %w", err))
	}

	var data map[string]string

	if err := json.Unmarshal(content, &data); err != nil {
		return fail(stderr, fmt.Errorf("--get: stdin is not json object with string values: %w", err))
	}

	value, found := data[argv[0]]

	if !found {
		return fail(stderr, fmt.Errorf("--get: there is no field >%s< in the json from stdin", argv[0]))
	}

	fmt.Fprintln(stdout, value)

	return 0
}
