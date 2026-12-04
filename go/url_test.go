package main

import (
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(name string) string {
		return values[name]
	}
}

func TestBaseURL(t *testing.T) {
	cases := []struct {
		schema, host, port, want string
	}{
		{"https", "stopsopa.github.io", "443", "https://stopsopa.github.io"},
		{"https", "stopsopa.github.io", "", "https://stopsopa.github.io"},
		{"https", "stopsopa.github.io.com", "4339", "https://stopsopa.github.io.com:4339"},
		{"http", "localhost", "80", "http://localhost"},
		{"http", "localhost", "443", "http://localhost:443"},
		{"http", " localhost ", " 8080 ", "http://localhost:8080"},
	}

	for _, c := range cases {
		got, err := baseURL(env(map[string]string{"CLIAUTH_SCHEMA": c.schema, "CLIAUTH_HOSTNAME": c.host, "CLIAUTH_PORT": c.port}))

		if err != nil {
			t.Errorf("%s %s %s: unexpected error: %v", c.schema, c.host, c.port, err)

			continue
		}

		if got != c.want {
			t.Errorf("%s %s %s: got >%s< want >%s<", c.schema, c.host, c.port, got, c.want)
		}
	}
}

func TestBaseURLErrors(t *testing.T) {
	cases := []struct {
		schema, host, port, want string
	}{
		{"", "localhost", "", "CLIAUTH_SCHEMA"},
		{"ftp", "localhost", "", "CLIAUTH_SCHEMA=>ftp<"},
		{"https", "", "", "CLIAUTH_HOSTNAME"},
		{"https", "localhost", "abc", "CLIAUTH_PORT=>abc<"},
	}

	for _, c := range cases {
		_, err := baseURL(env(map[string]string{"CLIAUTH_SCHEMA": c.schema, "CLIAUTH_HOSTNAME": c.host, "CLIAUTH_PORT": c.port}))

		if err == nil {
			t.Errorf("%s %s %s: expected an error", c.schema, c.host, c.port)

			continue
		}

		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("error >%v< doesn't contain >%s<", err, c.want)
		}
	}
}

func TestPagePath(t *testing.T) {
	cases := []struct {
		path, want string
	}{
		{"", ""},
		{"/", ""},
		{"  ", ""},
		{"/cliauth", "/cliauth"},
		{"cliauth", "/cliauth"},
		{"/cliauth/", "/cliauth"},
		{" /a/b-c/d.e// ", "/a/b-c/d.e"},
	}

	for _, c := range cases {
		got, err := pagePath(env(map[string]string{"CLIAUTH_PATH": c.path}))

		if err != nil {
			t.Errorf(">%s<: unexpected error: %v", c.path, err)

			continue
		}

		if got != c.want {
			t.Errorf(">%s<: got >%s< want >%s<", c.path, got, c.want)
		}
	}

	for _, path := range []string{"/a?b", "/a#b", "/a b", "/a//b", "/a/auth.html?x=1"} {
		_, err := pagePath(env(map[string]string{"CLIAUTH_PATH": path}))

		if err == nil || !strings.Contains(err.Error(), "CLIAUTH_PATH=>"+path+"<") {
			t.Errorf(">%s<: expected error with CLIAUTH_PATH, got: %v", path, err)
		}
	}

	// the public page of this project: origin + path is what the urls are built from
	origin, _ := baseURL(env(map[string]string{"CLIAUTH_SCHEMA": "https", "CLIAUTH_HOSTNAME": "stopsopa.github.io", "CLIAUTH_PORT": "443"}))

	path, _ := pagePath(env(map[string]string{"CLIAUTH_PATH": "/cliauth"}))

	if got := pageURL(origin+path, "?p=a&s=b"); got != "https://stopsopa.github.io/cliauth/auth.html?p=a&s=b" {
		t.Errorf("pageURL with path: got >%s<", got)
	}

	if got := deliveredURL(origin+path, "?p=a&s=b#own"); got != "https://stopsopa.github.io/cliauth/auth.html?p=a&s=b#delivered" {
		t.Errorf("deliveredURL with path: got >%s<", got)
	}
}

func TestTargetURL(t *testing.T) {
	base := "https://stopsopa.github.io"

	state := "0123456789abcdef0123456789abcdef"

	got := targetURL(base, "?p=a&s=b", 54321, state, []string{"username", "password"})

	if want := "https://stopsopa.github.io/auth.html?p=a&s=b#54321." + state + ".username,password"; got != want {
		t.Errorf("got >%s< want >%s<", got, want)
	}

	// own hash of the suffix is moved behind our part, after a slash
	got = targetURL(base, "?p=a&s=b#some_hash", 54321, state, []string{"password"})

	if want := "https://stopsopa.github.io/auth.html?p=a&s=b#54321." + state + ".password/some_hash"; got != want {
		t.Errorf("got >%s< want >%s<", got, want)
	}

	got = targetURL(base, "#only_hash", 1, state, []string{"password"})

	if want := "https://stopsopa.github.io/auth.html#1." + state + ".password/only_hash"; got != want {
		t.Errorf("got >%s< want >%s<", got, want)
	}
}

func TestPageDeliveredAndItem(t *testing.T) {
	base := "https://stopsopa.github.io"

	if got := pageURL(base, "?p=a&s=b#own"); got != "https://stopsopa.github.io/auth.html?p=a&s=b#own" {
		t.Errorf("pageURL: got >%s<", got)
	}

	if got := deliveredURL(base, "?p=a&s=b#own"); got != "https://stopsopa.github.io/auth.html?p=a&s=b#delivered" {
		t.Errorf("deliveredURL: got >%s<", got)
	}

	if got := manualURL(base, "?p=a&s=b", []string{"username", "password", "extra_data"}); got != "https://stopsopa.github.io/auth.html?p=a&s=b#manual.username,password,extra_data" {
		t.Errorf("manualURL: got >%s<", got)
	}

	if got := manualURL(base, "?p=a&s=b#own", []string{"password"}); got != "https://stopsopa.github.io/auth.html?p=a&s=b#manual.password/own" {
		t.Errorf("manualURL with own hash: got >%s<", got)
	}

	for value, want := range map[string]bool{"": false, " ": false, "true": true} {
		if got, err := jsonMode(env(map[string]string{"CLIAUTH_JSON": value})); err != nil || got != want {
			t.Errorf("jsonMode(%s): got %v %v", value, got, err)
		}
	}

	for _, value := range []string{"false", "1", "yes", "all", "TRUE"} {
		if _, err := jsonMode(env(map[string]string{"CLIAUTH_JSON": value})); err == nil || !strings.Contains(err.Error(), "CLIAUTH_JSON=>"+value+"<") {
			t.Errorf("jsonMode(%s): expected error, got %v", value, err)
		}
	}

	// the same cases as in web/lib/generatorState.test.js (generatorLink)
	for _, c := range []struct {
		suffix string
		fields []string
		want   string
	}{
		{"?p=github.com/a/b&s=x.sh", []string{"username", "password", "token", "extra_data"}, "?project=github.com/a/b&script=x.sh&fields=token:TOKEN,extra_data:EXTRA_DATA"},
		{"?p=a&s=b", []string{"password"}, "?project=a&script=b&username=false"},
		{"?p=a&s=b", []string{"username"}, "?project=a&script=b&password=false"},
		{"?test=abc&two=val#own", []string{"password"}, "?username=false"},
		{"#only_hash", []string{"username", "password"}, ""},
		// what is not a letter, a digit or * - . _ : , / is percent encoded, space is +
		{"?p=git@github.com:a/b c&s=d%26e~*", []string{"username", "password"}, "?project=git%40github.com:a/b+c&script=d%26e%7E*"},
	} {
		if got := generatorURL(base, c.suffix, c.fields); got != base+"/auth.html"+c.want {
			t.Errorf("generatorURL(%s, %v): got >%s< want >%s<", c.suffix, c.fields, got, base+"/auth.html"+c.want)
		}
	}

	info := newCallInfo("https://stopsopa.github.io/cliauth", Args{Suffix: "?p=a/b&s=x.sh", Fields: []string{"password", "abc"}})

	if info.Manual != "https://stopsopa.github.io/cliauth/auth.html?p=a/b&s=x.sh#manual.password,abc" ||
		info.Item != "?p=a/b&s=x.sh" ||
		info.Regex != `.*[?&]p=a/b&s=x\.sh([&#].*)?$` ||
		info.Generator != "https://stopsopa.github.io/cliauth/auth.html?project=a/b&script=x.sh&username=false&fields=abc:ABC" {
		t.Errorf("newCallInfo: got %+v", info)
	}

	// the same cases as in web/toBitwarden.test.js (toRegex)
	for suffix, want := range map[string]string{
		"?p=github.com/stopsopa/stopsopa.github.io&s=scripts/secureenv.sh": `.*[?&]p=github\.com/stopsopa/stopsopa\.github\.io&s=scripts/secureenv\.sh([&#].*)?$`,
		"?a=b&c=d":         `.*[?&]a=b&c=d([&#].*)?$`,
		"?a=b#some_hash":   `.*[?&]a=b([&#].*)?$`,
		"?a=b#hash?c=d":    `.*[?&]a=b([&#].*)?$`,
		"?&a=b&c=d&&":      `.*[?&]a=b&c=d([&#].*)?$`,
		"?a=(b)*[c]+^$|\\": `.*[?&]a=\(b\)\*\[c\]\+\^\$\|\\([&#].*)?$`,
		"#only_hash":       "(no query string in the url)",
		"?":                "(no query string in the url)",
	} {
		if got := itemRegex(suffix); got != want {
			t.Errorf("itemRegex(%s): got >%s< want >%s<", suffix, got, want)
		}
	}

	if got := itemName("?p=github.com/a/b&s=x.sh#own"); got != "?p=github.com/a/b&s=x.sh" {
		t.Errorf("itemName: got >%s<", got)
	}

	if got := itemName("#only_hash"); got != "(no query string in the url)" {
		t.Errorf("itemName without query: got >%s<", got)
	}
}
