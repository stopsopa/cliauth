package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseArgsDefaultMode(t *testing.T) {
	a, err := parseArgs([]string{"?a=b#my_hash"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a.Suffix != "?a=b#my_hash" || a.Mode != ModePlain || a.Timeout != 120 || a.Port != 0 || a.HTML || a.Export {
		t.Errorf("unexpected defaults: %+v", a)
	}

	if !reflect.DeepEqual(a.Fields, []string{"password"}) {
		t.Errorf("default field should be password, got %v", a.Fields)
	}
}

func TestParseArgsJSON(t *testing.T) {
	a, err := parseArgs([]string{"?a=b", "--json", "username", "password", "extra_data"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a.Mode != ModeJSON || !reflect.DeepEqual(a.Fields, []string{"username", "password", "extra_data"}) {
		t.Errorf("got mode %s fields %v", a.Mode, a.Fields)
	}
}

func TestParseArgsMap(t *testing.T) {
	a, err := parseArgs([]string{"?a=b", "--export", "--map", "username", "MY_USER", "password", "MY_PASS"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a.Mode != ModeMap || !a.Export {
		t.Errorf("got mode %s export %v", a.Mode, a.Export)
	}

	if !reflect.DeepEqual(a.Fields, []string{"username", "password"}) || !reflect.DeepEqual(a.Envs, []string{"MY_USER", "MY_PASS"}) {
		t.Errorf("got fields %v envs %v", a.Fields, a.Envs)
	}
}

// flags can be before and after the list of --json / --map: the list ends on the next argument starting with --
func TestParseArgsFlagsAroundTheList(t *testing.T) {
	a, err := parseArgs([]string{"#only_hash", "--browser", "Firefox", "--html", "--json", "username", "--timeout", "30", "--port", "4567"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a.Browser != "Firefox" || !a.HTML || a.Timeout != 30 || a.Port != 4567 {
		t.Errorf("got %+v", a)
	}

	if !reflect.DeepEqual(a.Fields, []string{"username"}) {
		t.Errorf("got fields %v", a.Fields)
	}
}

func TestParseArgsHelpAndVersion(t *testing.T) {
	if a, err := parseArgs([]string{"--help"}); err != nil || !a.Help {
		t.Errorf("--help: got %+v, %v", a, err)
	}

	if a, err := parseArgs([]string{"--version"}); err != nil || !a.Version {
		t.Errorf("--version: got %+v, %v", a, err)
	}
}

func TestParseArgsErrors(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		want string
	}{
		{"no arguments", []string{}, "first argument"},
		{"suffix without ? or #", []string{"a=b"}, "has to start with ? or #"},
		{"unknown flag", []string{"?a=b", "--unknown"}, "unknown argument >--unknown<"},
		{"second positional", []string{"?a=b", "encode"}, "unexpected argument >encode<"},
		{"json and map together", []string{"?a=b", "--json", "a", "--map", "b", "B"}, "only once and not together"},
		{"json without fields", []string{"?a=b", "--json"}, "--json expects at least one field"},
		{"map without fields", []string{"?a=b", "--map"}, "--map expects at least one field"},
		{"map not in pairs", []string{"?a=b", "--map", "username"}, "--map expects pairs"},
		{"invalid name of the field", []string{"?a=b", "--json", "user-name"}, "invalid name of the field >user-name<"},
		{"reserved name of the field", []string{"?a=b", "--json", "state"}, "invalid name of the field >state<"},
		{"duplicated fields", []string{"?a=b", "--json", "a", "a"}, "have to be unique"},
		{"invalid env var", []string{"?a=b", "--map", "username", "1USER"}, "invalid name of env var >1USER<"},
		{"export without map", []string{"?a=b", "--export", "--json", "a"}, "--export works only with --map"},
		{"browser without value", []string{"?a=b", "--browser"}, "--browser expects a value"},
		{"timeout not a number", []string{"?a=b", "--timeout", "abc"}, "--timeout expects"},
		{"timeout zero", []string{"?a=b", "--timeout", "0"}, "--timeout expects"},
		{"port out of range", []string{"?a=b", "--port", "70000"}, "--port expects"},
	}

	for _, c := range cases {
		_, err := parseArgs(c.argv)

		if err == nil {
			t.Errorf("%s: expected an error", c.name)

			continue
		}

		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error >%v< doesn't contain >%s<", c.name, err, c.want)
		}
	}
}
