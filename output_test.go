package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFormatOutputPlain(t *testing.T) {
	a := Args{Mode: ModePlain, Fields: []string{"password"}}

	if got := formatOutput(a, []string{"se'cret \"x\""}); got != "se'cret \"x\"" {
		t.Errorf("got >%s<", got)
	}
}

func TestFormatOutputJSON(t *testing.T) {
	// order of the fields as given, not alphabetical
	a := Args{Mode: ModeJSON, Fields: []string{"username", "password", "abc"}}

	got := formatOutput(a, []string{"admin", "a\"b\\c<d>&\n", ""})

	want := `{"username":"admin","password":"a\"b\\c<d>&\n","abc":""}`

	if got != want {
		t.Errorf("got >%s< want >%s<", got, want)
	}
}

func TestFormatOutputMap(t *testing.T) {
	a := Args{Mode: ModeMap, Fields: []string{"username", "password"}, Envs: []string{"MY_USER", "MY_PASS"}}

	values := []string{"admin", "it's $HOME `id` \"x\""}

	want := "MY_USER='admin'\nMY_PASS='it'\\''s $HOME `id` \"x\"'"

	if got := formatOutput(a, values); got != want {
		t.Errorf("got >%s< want >%s<", got, want)
	}

	a.Export = true

	want = "export MY_USER='admin'\nexport MY_PASS='it'\\''s $HOME `id` \"x\"'"

	if got := formatOutput(a, values); got != want {
		t.Errorf("export: got >%s< want >%s<", got, want)
	}
}

func TestRunGet(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--get", "password"}, strings.NewReader(`{"username":"admin","password":"a b"}`), &stdout, &stderr, env(nil))

	if code != 0 || stdout.String() != "a b\n" {
		t.Errorf("got code %d stdout >%s< stderr >%s<", code, stdout.String(), stderr.String())
	}

	stdout.Reset()

	code = run([]string{"--get", "missing"}, strings.NewReader(`{"username":"admin"}`), &stdout, &stderr, env(nil))

	if code != 1 || stdout.String() != "" || !strings.Contains(stderr.String(), "there is no field >missing<") {
		t.Errorf("missing field: got code %d stdout >%s< stderr >%s<", code, stdout.String(), stderr.String())
	}

	stderr.Reset()

	code = run([]string{"--get", "a"}, strings.NewReader("not json"), &stdout, &stderr, env(nil))

	if code != 1 || !strings.Contains(stderr.String(), "stdin is not json") {
		t.Errorf("not json: got code %d stderr >%s<", code, stderr.String())
	}
}

func TestRunErrorsBeforeAnythingIsOpened(t *testing.T) {
	var stdout, stderr bytes.Buffer

	// wrong arguments
	code := run([]string{"no_question_mark"}, strings.NewReader(""), &stdout, &stderr, env(nil))

	if code != 1 || stdout.String() != "" || !strings.Contains(stderr.String(), "cliauth error:") {
		t.Errorf("got code %d stdout >%s< stderr >%s<", code, stdout.String(), stderr.String())
	}

	stderr.Reset()

	// env vars not defined
	code = run([]string{"?a=b"}, strings.NewReader(""), &stdout, &stderr, env(nil))

	if code != 1 || !strings.Contains(stderr.String(), "CLIAUTH_SCHEMA") {
		t.Errorf("got code %d stderr >%s<", code, stderr.String())
	}

	stderr.Reset()

	code = run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr, env(nil))

	if code != 0 || stdout.String() != "dev\n" {
		t.Errorf("--version: got code %d stdout >%s<", code, stdout.String())
	}
}
