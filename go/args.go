package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// output modes
const (
	ModePlain = "plain"
	ModeJSON  = "json"
	ModeMap   = "map"
)

// Args is everything what can be given in the command line.
type Args struct {
	// what goes after /auth.html: query and/or hash, starts with ? or #
	Suffix string
	// particular browser, empty = default of the system
	Browser string
	// ModePlain | ModeJSON | ModeMap
	Mode string
	// names of the fields to render in the browser
	Fields []string
	// only for ModeMap: names of env vars, the same order as Fields
	Envs []string
	// true: read html from stdin and show it on the page above the fields
	HTML bool
	// only for ModeMap: "export ENV='value'" instead of "ENV='value'"
	Export bool
	// seconds to wait for the values
	Timeout int
	// port of the listener, 0 = free port picked by the system
	Port    int
	Help    bool
	Version bool
}

var fieldReg = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

var envReg = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// field with one of these in the name is a secret: masked in the browser, not echoed in the terminal
var maskedReg = regexp.MustCompile(`(?i)pass|secret|token`)

// parseArgs extracts everything from the arguments of the command line and validates it.
// --json and --map collect all following arguments up to the next argument starting with "--".
//
//	parseArgs([]string{"?a=b"})                                            plain, fields: password
//	parseArgs([]string{"?a=b", "--json", "username", "password"})          json
//	parseArgs([]string{"?a=b", "--html", "--map", "username", "MY_USER"})  map, html from stdin
func parseArgs(argv []string) (Args, error) {
	a := Args{Mode: ModePlain, Timeout: 120}

	// what the currently processed argument belongs to: "" | ModeJSON | ModeMap
	collecting := ""

	suffixGiven := false

	var list []string

	for i := 0; i < len(argv); i++ {
		arg := argv[i]

		switch {
		case arg == "--help" || arg == "-h":
			a.Help = true

			return a, nil
		case arg == "--version":
			a.Version = true

			return a, nil
		case arg == "--browser" || arg == "--timeout" || arg == "--port":
			i++

			if i >= len(argv) {
				return a, fmt.Errorf("%s expects a value", arg)
			}

			value := argv[i]

			collecting = ""

			switch arg {
			case "--browser":
				a.Browser = value
			case "--timeout":
				seconds, err := strconv.Atoi(value)

				if err != nil || seconds < 1 {
					return a, fmt.Errorf("--timeout expects number of seconds greater than 0, it is >%s<", value)
				}

				a.Timeout = seconds
			case "--port":
				port, err := strconv.Atoi(value)

				if err != nil || port < 0 || port > 65535 {
					return a, fmt.Errorf("--port expects number 0 - 65535, it is >%s<", value)
				}

				a.Port = port
			}
		case arg == "--html":
			a.HTML = true

			collecting = ""
		case arg == "--export":
			a.Export = true

			collecting = ""
		case arg == "--json" || arg == "--map":
			if a.Mode != ModePlain {
				return a, errors.New("--json and --map can be used only once and not together")
			}

			a.Mode = strings.TrimPrefix(arg, "--")

			collecting = a.Mode
		case strings.HasPrefix(arg, "--"):
			return a, fmt.Errorf("unknown argument >%s<", arg)
		case collecting == "":
			// second value which is not a flag and not a value of a flag - most likely arguments
			// of the calling script passed here by mistake ("${@}")
			if suffixGiven {
				return a, fmt.Errorf("unexpected argument >%s<, the suffix is already given >%s<", arg, a.Suffix)
			}

			a.Suffix = arg

			suffixGiven = true
		default:
			list = append(list, arg)
		}
	}

	if !strings.HasPrefix(a.Suffix, "?") && !strings.HasPrefix(a.Suffix, "#") {
		return a, fmt.Errorf("first argument (query and/or hash to add after /auth.html) is required and has to start with ? or #, it is >%s<", a.Suffix)
	}

	a.Fields = []string{"password"}

	if a.Mode == ModeJSON {
		a.Fields = list
	}

	if a.Mode == ModeMap {
		if len(list)%2 != 0 {
			return a, fmt.Errorf("--map expects pairs: <field> <ENV> [<field> <ENV> ...], got %d values", len(list))
		}

		a.Fields = nil

		for i := 0; i < len(list); i += 2 {
			a.Fields = append(a.Fields, list[i])

			a.Envs = append(a.Envs, list[i+1])
		}
	}

	if len(a.Fields) == 0 {
		return a, fmt.Errorf("--%s expects at least one field", a.Mode)
	}

	seen := map[string]bool{}

	for _, field := range a.Fields {
		if !fieldReg.MatchString(field) || field == "state" {
			return a, fmt.Errorf("invalid name of the field >%s<, allowed characters: a-z A-Z 0-9 _ (\"state\" is reserved)", field)
		}

		if seen[field] {
			return a, fmt.Errorf("names of the fields have to be unique: %s", strings.Join(a.Fields, ", "))
		}

		seen[field] = true
	}

	for _, env := range a.Envs {
		if !envReg.MatchString(env) {
			return a, fmt.Errorf("invalid name of env var >%s<", env)
		}
	}

	if a.Export && a.Mode != ModeMap {
		return a, errors.New("--export works only with --map")
	}

	return a, nil
}
