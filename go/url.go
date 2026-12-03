package main

import (
	"fmt"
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
// fills them in and the user copies the values to the terminal. Without the hash the page would not know
// which fields are asked for.
func manualURL(base string, suffix string, fields []string) string {
	query, hash := splitSuffix(suffix)

	target := fmt.Sprintf("%s/auth.html%s#manual.%s", base, query, strings.Join(fields, ","))

	if hash != "" {
		target += "/" + hash
	}

	return target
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
