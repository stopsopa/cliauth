package main

import (
	"bufio"
	"bytes"
	"os"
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

func TestParsePasted(t *testing.T) {
	fields := []string{"username", "password", "abc"}

	// every value is base64: "YWRtaW4=" = admin, "c2VjcmV0" = secret, "xbzDs8WCxIc=" = żółć (utf-8), "eCB5" = "x y"
	cases := []struct {
		text string
		want []string
	}{
		{`{"username":"YWRtaW4=","password":"c2VjcmV0","abc":"eCB5"}`, []string{"admin", "secret", "x y"}},
		// order of the keys doesn't matter, unknown keys are ignored, empty value
		{`{"other":1,"abc":"","password":"c2VjcmV0","username":"xbzDs8WCxIc="}`, []string{"żółć", "secret", ""}},
		// pretty printed
		{"{\n  \"username\": \"YWRtaW4=\",\n  \"password\": \"\",\n  \"abc\": \"YQ==\"\n}", []string{"admin", "", "a"}},
	}

	for _, c := range cases {
		got, err := parsePasted(c.text, fields)

		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf(">%s<: got %q %v, want %q", c.text, got, err, c.want)
		}
	}

	errors := map[string]string{
		`{"username":"YQ==","password":"YQ=="}`:             "there is no field >abc<",
		`{"username":"YQ==","password":1,"abc":"YQ=="}`:     "field >password< in the pasted json is not a string",
		`{"username":"YQ==","password":"!!!","abc":"YQ=="}`: "field >password< in the pasted json is not encoded with base64",
		// a plain value, not from the page
		`{"username":"admin","password":"YQ==","abc":"YQ=="}`: "field >username< in the pasted json is not encoded with base64",
		`["a"]`: "cannot unmarshal",
	}

	for text, want := range errors {
		_, err := parsePasted(text, fields)

		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf(">%s<: got error %v, want >%s<", text, err, want)
		}
	}
}

func TestAskJSON(t *testing.T) {
	a, err := parseArgs([]string{"?a=b", "--json", "username", "password"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var output bytes.Buffer

	var calls []string

	// Enter before pasting is ignored, then the json in one line
	values, err := askJSON(a, bufio.NewReader(strings.NewReader("\n"+`{"username":"YWRtaW4=","password":"c2VjcmV0"}`+"\n")), &output, echoRecorder(&calls))

	if err != nil || !reflect.DeepEqual(values, []string{"admin", "secret"}) {
		t.Errorf("got %q %v", values, err)
	}

	// paste mode (no echo, no line editing) switched on for the paste and off after it
	if !reflect.DeepEqual(calls, []string{"on", "off"}) {
		t.Errorf("got calls of setPaste %v", calls)
	}

	if want := "  paste the json copied from the page (not echoed), then Enter: \n"; output.String() != want {
		t.Errorf("got prompt >%s<", output.String())
	}

	// pasted in many lines, and a line longer than the limit of a terminal in line mode (1024 bytes on macOS)
	long := strings.Repeat("eHh4", 2000)

	values, err = askJSON(a, bufio.NewReader(strings.NewReader("{\n  \"username\": \""+long+"\",\n  \"password\": \"cA==\"\n}\n")), &output, echoRecorder(&calls))

	if err != nil || !reflect.DeepEqual(values, []string{strings.Repeat("xxx", 2000), "p"}) {
		t.Errorf("many lines: got error %v", err)
	}

	for input, want := range map[string]string{
		"admin\n":                                "is not the json from the page",
		`{"username":"YQ=="}` + "\n":             "there is no field >password<",
		`{"username":"YQ==",` + "\n":             "can't read the pasted json",
		"":                                       "the terminal was closed before the json was provided",
		`{"username":"YQ==","password":}` + "\n": "can't read the pasted json",
	} {
		_, err := askJSON(a, bufio.NewReader(strings.NewReader(input)), &output, echoRecorder(&calls))

		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf(">%s<: got error %v, want >%s<", input, err, want)
		}
	}
}

func TestAskJSONPlainAsksAgainForEmptyPassword(t *testing.T) {
	a, err := parseArgs([]string{"?a=b"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var output bytes.Buffer

	var calls []string

	values, err := askJSON(a, bufio.NewReader(strings.NewReader(`{"password":""}`+"\n"+`{"password":"c2VjcmV0"}`+"\n")), &output, echoRecorder(&calls))

	if err != nil || !reflect.DeepEqual(values, []string{"secret"}) {
		t.Errorf("got %q %v", values, err)
	}

	if !strings.Contains(output.String(), "cliauth: empty password - try again") {
		t.Errorf("got output >%s<", output.String())
	}
}

func TestPaint(t *testing.T) {
	// not a terminal (a buffer, a file): the text is left as it is
	var buffer bytes.Buffer

	if got := paint(&buffer, "7")("url"); got != "url" {
		t.Errorf("buffer: got >%q<", got)
	}

	file, err := os.CreateTemp(t.TempDir(), "paint")

	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	if got := paint(file, "32")("name"); got != "name" {
		t.Errorf("file: got >%q<", got)
	}

	// a terminal (a character device): wrapped in the color and reset, unless NO_COLOR is defined
	device, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)

	if err != nil {
		t.Skip("no character device to test with")
	}

	defer device.Close()

	t.Setenv("NO_COLOR", "")

	if got := paint(device, "34")("regex"); got != "\x1b[34mregex\x1b[0m" {
		t.Errorf("device: got >%q<", got)
	}

	t.Setenv("NO_COLOR", "1")

	if got := paint(device, "34")("regex"); got != "regex" {
		t.Errorf("NO_COLOR: got >%q<", got)
	}
}

func TestDescribe(t *testing.T) {
	info := callInfo{Manual: "MANUAL", Item: "ITEM", Regex: "REGEX", Generator: "GENERATOR"}

	var output bytes.Buffer

	// terminal mode: the page to open by hand is printed by the caller, last - not here
	describe(&output, info, false)

	for _, want := range []string{"name:                             ITEM\n", "URI (match: Regular expression):  REGEX\n", "\n    GENERATOR\n"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("no >%s< in >%s<", want, output.String())
		}
	}

	if strings.Contains(output.String(), "MANUAL") {
		t.Errorf("the page to open by hand should not be here: >%s<", output.String())
	}

	// not a terminal: no colors
	if strings.Contains(output.String(), "\x1b") {
		t.Errorf("colors in the output which is not a terminal: >%q<", output.String())
	}

	// browser mode: mentioned as an alternative, after the generator
	output.Reset()

	describe(&output, info, true)

	if generator, manual := strings.Index(output.String(), "GENERATOR"), strings.Index(output.String(), "\n    MANUAL\n"); generator == -1 || manual < generator {
		t.Errorf("got >%s<", output.String())
	}
}
