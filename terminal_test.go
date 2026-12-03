package main

import (
	"bufio"
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// records calls of setEcho: "off" before a secret is typed, "on" after
func echoRecorder(calls *[]string) func(on bool) {
	return func(on bool) {
		if on {
			*calls = append(*calls, "on")
		} else {
			*calls = append(*calls, "off")
		}
	}
}

func TestAskFieldsJSON(t *testing.T) {
	a, err := parseArgs([]string{"?a=b", "--json", "username", "password", "abc"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var output bytes.Buffer

	var calls []string

	// empty value is accepted in this mode, \r of windows line ending is removed
	values, err := askFields(a, bufio.NewReader(strings.NewReader("admin\r\nse cret\n\n")), &output, echoRecorder(&calls))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(values, []string{"admin", "se cret", ""}) {
		t.Errorf("got values %q", values)
	}

	// only "password" is a secret
	if !reflect.DeepEqual(calls, []string{"off", "on"}) {
		t.Errorf("got calls of setEcho %v", calls)
	}

	if want := "  username:   password (not echoed): \n  abc: "; output.String() != want {
		t.Errorf("got prompts >%s< want >%s<", output.String(), want)
	}
}

func TestAskFieldsPlainAsksAgainForEmptyPassword(t *testing.T) {
	a, err := parseArgs([]string{"?a=b"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var output bytes.Buffer

	var calls []string

	values, err := askFields(a, bufio.NewReader(strings.NewReader("\n\nsecret\n")), &output, echoRecorder(&calls))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(values, []string{"secret"}) {
		t.Errorf("got values %q", values)
	}

	if strings.Count(output.String(), "empty password - try again") != 2 {
		t.Errorf("expected two retries, got output >%s<", output.String())
	}
}

func TestAskFieldsLastLineWithoutNewline(t *testing.T) {
	a, _ := parseArgs([]string{"?a=b", "--json", "username"})

	var output bytes.Buffer

	var calls []string

	values, err := askFields(a, bufio.NewReader(strings.NewReader("admin")), &output, echoRecorder(&calls))

	if err != nil || !reflect.DeepEqual(values, []string{"admin"}) {
		t.Errorf("got values %q error %v", values, err)
	}
}

func TestAskFieldsInputClosed(t *testing.T) {
	a, _ := parseArgs([]string{"?a=b", "--json", "username", "password"})

	var output bytes.Buffer

	var calls []string

	_, err := askFields(a, bufio.NewReader(strings.NewReader("admin\n")), &output, echoRecorder(&calls))

	if err == nil || !strings.Contains(err.Error(), "the terminal was closed before all values were provided") {
		t.Errorf("expected error about closed terminal, got %v", err)
	}

	// echo is switched back on also when asking fails
	if !reflect.DeepEqual(calls, []string{"off", "on"}) {
		t.Errorf("got calls of setEcho %v", calls)
	}
}
