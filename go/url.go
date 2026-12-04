package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var portReg = regexp.MustCompile(`^[0-9]*$`)

// pathReg: segments of a path, each starting with a slash. No ? # (they belong to the suffix), no whitespaces.
var pathReg = regexp.MustCompile(`^(/[^/?#\s]+)*$`)

// baseURL builds the address of the server where web/auth.html is deployed (its origin), from 3 env vars:
//
//	CLIAUTH_SCHEMA    required, "http" or "https"
//	CLIAUTH_HOSTNAME  required
//	CLIAUTH_PORT      optional, digits. Not added when empty or default for the schema (https + 443, http + 80)
//
//	https + stopsopa.github.io + 443   ->  https://stopsopa.github.io
//	http  + localhost + 4339           ->  http://localhost:4339
//
// It is also the only origin allowed (CORS) to talk to the listener.
// The directory of auth.html on that server is a separate thing: pagePath().
func baseURL(getenv func(string) string) (string, error) {
	schema := strings.TrimSpace(getenv("CLIAUTH_SCHEMA"))

	host := strings.TrimSpace(getenv("CLIAUTH_HOSTNAME"))

	port := strings.TrimSpace(getenv("CLIAUTH_PORT"))

	if schema != "http" && schema != "https" {
		return "", fmt.Errorf("env var CLIAUTH_SCHEMA=>%s< should be 'http' or 'https'", schema)
	}

	if host == "" {
		return "", fmt.Errorf("env var CLIAUTH_HOSTNAME is not defined or empty")
	}

	if !portReg.MatchString(port) {
		return "", fmt.Errorf("env var CLIAUTH_PORT=>%s< should be a number or empty", port)
	}

	base := schema + "://" + host

	isDefault := port == "" || (schema == "https" && port == "443") || (schema == "http" && port == "80")

	if !isDefault {
		base += ":" + port
	}

	return base, nil
}

// pagePath: the directory of auth.html on the server, from the 4th env var:
//
//	CLIAUTH_PATH      optional. Empty: auth.html is in the root of the server: <server>/auth.html
//
//	"/cliauth"   ->  "/cliauth"     <server>/cliauth/auth.html (GitHub Pages of a project: https://stopsopa.github.io/cliauth/auth.html)
//	"cliauth/"   ->  "/cliauth"     leading slash is added, trailing ones are removed
//	"" or "/"    ->  ""             <server>/auth.html
//
// The result is added to the origin (baseURL()), it is never a part of the origin itself.
func pagePath(getenv func(string) string) (string, error) {
	raw := strings.TrimSpace(getenv("CLIAUTH_PATH"))

	path := strings.TrimRight(raw, "/")

	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	if !pathReg.MatchString(path) {
		return "", fmt.Errorf("env var CLIAUTH_PATH=>%s< should be a path of a directory like '/cliauth' (no ? # or whitespaces), or empty", raw)
	}

	return path, nil
}

// splitSuffix: "?a=b#own" -> "?a=b", "own"
func splitSuffix(suffix string) (string, string) {
	index := strings.Index(suffix, "#")

	if index == -1 {
		return suffix, ""
	}

	return suffix[:index], suffix[index+1:]
}

// pageURL is the url of the landing page as the user knows it.
func pageURL(base string, suffix string) string {
	return base + "/auth.html" + suffix
}

// targetURL is the url opened in the browser: <page><query>#<port>.<state>.<field>,<field>[/<own hash>]
// There can be only one hash in the url, so own hash of the suffix is moved behind our part, after a slash.
// The page restores "<page><query>#<own hash>" in the address bar after reading our part.
func targetURL(base string, suffix string, port int, state string, fields []string) string {
	query, hash := splitSuffix(suffix)

	target := fmt.Sprintf("%s/auth.html%s#%d.%s.%s", base, query, port, state, strings.Join(fields, ","))

	if hash != "" {
		target += "/" + hash
	}

	return target
}

// manualURL is the url printed in terminal mode, to be opened in the browser by hand:
// <page><query>#manual.<field>,<field>[/<own hash>]
// The page shows these fields without sending them anywhere (MANUAL MODE of auth.html): the password manager
// fills them in and the user copies the values to the terminal - one by one, or all at once as one json.
//
// What the page has to know (the fields) travels in the fragment (after #), never in the query: the fragment
// is not sent to the server, the page removes it from the address bar right after reading it, and what Bitwarden
// matches the login item by (the query, see itemRegex) stays exactly as the script gave it.
func manualURL(base string, suffix string, fields []string) string {
	query, hash := splitSuffix(suffix)

	target := fmt.Sprintf("%s/auth.html%s#manual.%s", base, query, strings.Join(fields, ","))

	if hash != "" {
		target += "/" + hash
	}

	return target
}

// queryEscape writes a value of a query parameter the way the generator of web/auth.html does
// (URLSearchParams + readable : , / - see web/lib/queryparams/core/queryParams.js, stringifySearchParams):
// space is +, a-z A-Z 0-9 * - . _ : , / stay as they are, everything else is percent encoded.
func queryEscape(value string) string {
	escaped := url.QueryEscape(value)

	for from, to := range map[string]string{"%3A": ":", "%2C": ",", "%2F": "/", "%2A": "*", "~": "%7E"} {
		escaped = strings.ReplaceAll(escaped, from, to)
	}

	return escaped
}

// generatorURL is the url of the generator (web/auth.html opened directly) prepopulated with what this call
// knows - the same link as "generator" at the bottom of the page opened by cliauth:
//
//	?p=<project>&s=<script> of the suffix  ->  project, script
//	the fields                             ->  username / password checkboxes (only "false" is written:
//	                                           both are checked by default) + extra fields (name:ENV,name:ENV)
//
// Names of env vars and the mode (--map / --json) are defaults there: env var = name in upper case.
// The same result as generatorLink() of web/lib/generatorState.js: the same parameters in the same order,
// a parameter equal to its default is not in the url.
//
//	"?p=github.com/a/b&s=x.sh", [password token]
//	->  <base>/auth.html?project=github.com/a/b&script=x.sh&username=false&fields=token:TOKEN
func generatorURL(base string, suffix string, fields []string) string {
	query, _ := splitSuffix(suffix)

	// a broken query of the suffix: what could be read is used, never fatal - it is only a link
	call, _ := url.ParseQuery(strings.TrimPrefix(query, "?"))

	has := func(name string) bool {
		for _, field := range fields {
			if field == name {
				return true
			}
		}

		return false
	}

	params := []string{}

	if project := call.Get("p"); project != "" {
		params = append(params, "project="+queryEscape(project))
	}

	if script := call.Get("s"); script != "" {
		params = append(params, "script="+queryEscape(script))
	}

	if !has("username") {
		params = append(params, "username=false")
	}

	if !has("password") {
		params = append(params, "password=false")
	}

	extra := []string{}

	for _, field := range fields {
		if field != "username" && field != "password" {
			extra = append(extra, field+":"+strings.ToUpper(field))
		}
	}

	if len(extra) > 0 {
		params = append(params, "fields="+queryEscape(strings.Join(extra, ",")))
	}

	target := base + "/auth.html"

	if len(params) > 0 {
		target += "?" + strings.Join(params, "&")
	}

	return target
}

// callInfo: everything worth knowing about one call of cliauth, printed to stderr in every mode (describe()).
type callInfo struct {
	// the page for these values to open by hand (MANUAL MODE of auth.html) - manualURL()
	Manual string
	// name of the login item in Bitwarden - itemName()
	Item string
	// regular expression for the field "URI" of that item - itemRegex()
	Regex string
	// the generator prepopulated with this call - generatorURL()
	Generator string
}

func newCallInfo(base string, a Args) callInfo {
	return callInfo{
		Manual:    manualURL(base, a.Suffix, a.Fields),
		Item:      itemName(a.Suffix),
		Regex:     itemRegex(a.Suffix),
		Generator: generatorURL(base, a.Suffix, a.Fields),
	}
}

// jsonMode: env var CLIAUTH_JSON, read only in terminal mode (CLIAUTH_NO_BROWSER=true).
// It only decides what the terminal asks for, the page is the same in both cases:
//
//	not defined / empty  ->  false   the fields are asked one by one
//	"true"               ->  true    asked once, for the json with all values which the page shows and copies
//	                                 (every value in it is encoded with base64)
func jsonMode(getenv func(string) string) (bool, error) {
	switch value := strings.TrimSpace(getenv("CLIAUTH_JSON")); value {
	case "":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("env var CLIAUTH_JSON=>%s< should be 'true' or not defined", value)
	}
}

// deliveredURL: where the listener sends the browser back after regular form POST (see server.go)
func deliveredURL(base string, suffix string) string {
	query, _ := splitSuffix(suffix)

	return base + "/auth.html" + query + "#delivered"
}

// characters with a meaning in a regular expression, the same set as in web/toBitwarden.js (SPECIAL)
var regexSpecial = regexp.MustCompile(`[.*+?^${}()|[\]\\]`)

// itemRegex is the regular expression for the field "URI" of the login item in Bitwarden
// (match detection "Regular expression") matching the query of the suffix on any server:
//
//	"?p=github.com/a/b&s=x.sh#own"  ->  .*[?&]p=github\.com/a/b&s=x\.sh([&#].*)?$
//
// The same result as toRegex() of web/toBitwarden.js, which the generator shows.
func itemRegex(suffix string) string {
	query, _ := splitSuffix(suffix)

	// ? from the beginning, & from the beginning and from the end are not part of any parameter
	query = strings.Trim(strings.TrimPrefix(query, "?"), "&")

	if query == "" {
		return "(no query string in the url)"
	}

	return ".*[?&]" + regexSpecial.ReplaceAllString(query, `\$0`) + "([&#].*)?$"
}

// itemName is the query string of the suffix - by convention the name of the login item in Bitwarden.
func itemName(suffix string) string {
	query, _ := splitSuffix(suffix)

	if query == "" || query == "?" {
		return "(no query string in the url)"
	}

	return query
}
