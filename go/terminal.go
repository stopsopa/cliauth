package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
)

// runTerminal is the terminal mode (CLIAUTH_NO_BROWSER=true): for pure terminal environment (ssh, no browser).
// No listener, no browser:
//  1. prints the url to open in a browser by hand (MANUAL MODE of auth.html: the fields with "Copy" buttons,
//     nothing is sent anywhere) and the name of the login item in Bitwarden,
//     to find the values in the password manager manually (to stderr: stdout is only for the values)
//  2. asks for each field, one by one. With asJSON (CLIAUTH_JSON=true, see jsonMode in url.go): asks once,
//     for the json with all values which the page shows and copies
//
// Input is the terminal itself (/dev/tty), not stdin: stdin might be the html for --html or a pipe
// and stdout is usually captured by $(...). Where there is no /dev/tty (windows, no terminal at all)
// stdin is used - then typed secrets are echoed.
func runTerminal(a Args, info callInfo, asJSON bool, stderr io.Writer) ([]string, error) {
	var input io.Reader = os.Stdin

	setEcho := func(on bool) {}

	// see askJSON
	setPaste := func(on bool) {}

	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)

	if err == nil {
		defer tty.Close()

		input = tty

		// stty changes the terminal given to it as stdin. Errors are ignored: worst case the secret is echoed
		setEcho = func(on bool) {
			mode := "-echo"

			if on {
				mode = "echo"
			}

			cmd := exec.Command("stty", mode)

			cmd.Stdin = tty

			_ = cmd.Run()
		}

		// Pasting: not echoed, and without the line editing of the terminal (-icanon) - with it a line
		// can't be longer than 1024 bytes on macOS (4096 on linux), a json with a few values is easily longer
		setPaste = func(on bool) {
			modes := []string{"echo", "icanon"}

			if on {
				modes = []string{"-echo", "-icanon"}
			}

			cmd := exec.Command("stty", modes...)

			cmd.Stdin = tty

			_ = cmd.Run()
		}
	} else if a.HTML {
		return nil, errors.New("CLIAUTH_NO_BROWSER=true needs a terminal to ask for the values: can't open /dev/tty and stdin is taken by --html")
	}

	// Ctrl+C while a secret is typed would leave the terminal without echo
	interrupted := make(chan os.Signal, 1)

	signal.Notify(interrupted, os.Interrupt)

	defer signal.Stop(interrupted)

	go func() {
		<-interrupted

		setPaste(false)

		fmt.Fprintln(stderr, "\ncliauth error: cancelled with Ctrl+C")

		os.Exit(1)
	}()

	fmt.Fprint(stderr, "\ncliauth: CLIAUTH_NO_BROWSER=true - terminal mode: no listener, no browser\n")

	describe(stderr, info, false)

	// the url to visit is the last thing printed before the prompt
	fmt.Fprintf(stderr, `  open this url in any browser with Bitwarden (also on another machine): it shows the fields,
  Bitwarden fills them in. %s - nothing is sent anywhere from that page

    %s

  provide the values (Ctrl+C to cancel):

`, map[bool]string{
		false: `Copy each value with its "Copy" button`,
		true:  `Copy all of them at once with the button "Copy json" under the fields`,
	}[asJSON], paint(stderr, "7")(info.Manual))

	var values []string

	if asJSON {
		values, err = askJSON(a, bufio.NewReader(input), stderr, setPaste)
	} else {
		values, err = askFields(a, bufio.NewReader(input), stderr, setEcho)
	}

	if err != nil {
		return nil, err
	}

	fmt.Fprintln(stderr)

	return values, nil
}

// describe prints what is worth knowing about this call, the same in every mode (browser, terminal,
// terminal with CLIAUTH_JSON): the login item in Bitwarden (name green, the regular expression blue) and
// the url of the generator (black on green).
//
// The url to visit is never here: it is printed by the caller as the LAST thing before waiting for the values,
// in reverse colors - in terminal mode the page to open by hand (runTerminal), in browser mode the url which
// is being opened (runListener). withManual: browser mode, where the page to open by hand is only
// an alternative - mentioned here, without the reverse colors.
func describe(stderr io.Writer, info callInfo, withManual bool) {
	green, blue, blackOnGreen := paint(stderr, "32"), paint(stderr, "34"), paint(stderr, "30;42")

	fmt.Fprintf(stderr, `
  login item in Bitwarden:
    name:                             %s
    URI (match: Regular expression):  %s

  generator of this call (to change the fields and get the snippet again):

    %s

`, green(info.Item), blue(info.Regex), blackOnGreen(info.Generator))

	if withManual {
		fmt.Fprintf(stderr, `  the same page to open by hand, e.g. on another machine (the fields with "Copy" buttons, nothing is sent from it):

    %s

`, info.Manual)
	}
}

// paint returns a function which wraps a text in given ansi color code - or leaves it as it is when the output
// is not a terminal (redirected to a file, captured) or NO_COLOR is defined (https://no-color.org).
// Only the text itself is wrapped, so selecting it in the terminal copies exactly the text.
func paint(output io.Writer, code string) func(text string) string {
	plain := func(text string) string { return text }

	if os.Getenv("NO_COLOR") != "" {
		return plain
	}

	file, ok := output.(*os.File)

	if !ok {
		return plain
	}

	info, err := file.Stat()

	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return plain
	}

	return func(text string) string {
		return "\x1b[" + code + "m" + text + "\x1b[0m"
	}
}

// askFields asks for all fields in the order they were given in the command line.
// The same rule as in the browser: default mode doesn't accept empty password (asks again),
// other modes accept empty values.
func askFields(a Args, input *bufio.Reader, output io.Writer, setEcho func(on bool)) ([]string, error) {
	values := make([]string, 0, len(a.Fields))

	for _, field := range a.Fields {
		for {
			value, err := askField(field, input, output, setEcho)

			if err != nil {
				return nil, err
			}

			if a.Mode == ModePlain && value == "" {
				fmt.Fprintln(output, "cliauth: empty password - try again")

				continue
			}

			values = append(values, value)

			break
		}
	}

	return values, nil
}

// askField asks for one field: prompt, then one line of input.
// Field with "pass", "secret" or "token" in the name is not echoed.
func askField(field string, input *bufio.Reader, output io.Writer, setEcho func(on bool)) (string, error) {
	masked := maskedReg.MatchString(field)

	if masked {
		fmt.Fprintf(output, "  %s (not echoed): ", field)

		setEcho(false)
	} else {
		fmt.Fprintf(output, "  %s: ", field)
	}

	line, err := input.ReadString('\n')

	if masked {
		setEcho(true)

		// Enter of the user was not echoed
		fmt.Fprintln(output)
	}

	// end of input without anything typed (Ctrl+D, closed terminal)
	if err != nil && line == "" {
		return "", errors.New("the terminal was closed before all values were provided")
	}

	return strings.TrimRight(line, "\r\n"), nil
}

// parsePasted reads the json which MANUAL MODE of auth.html builds - only the values, EVERY one of them
// encoded with base64 (of utf-8), always:
//
//	{"username":"YWRtaW4=","password":"c2VjcmV0","abc":""}
//
// base64: nothing is readable at a glance and nothing in a value (quotes, spaces, new lines) can break the paste.
// Returns the decoded values in the order of the fields. Every asked field has to be there, as a string.
func parsePasted(text string, fields []string) ([]string, error) {
	var data map[string]json.RawMessage

	if err := json.Unmarshal([]byte(text), &data); err != nil {
		return nil, err
	}

	values := make([]string, 0, len(fields))

	for _, field := range fields {
		raw, found := data[field]

		if !found {
			return nil, fmt.Errorf("there is no field >%s< in the pasted json (is it the json of this call?)", field)
		}

		var value string

		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("field >%s< in the pasted json is not a string", field)
		}

		decoded, err := base64.StdEncoding.DecodeString(value)

		if err != nil {
			return nil, fmt.Errorf("field >%s< in the pasted json is not encoded with base64 (is it the json copied from the page?)", field)
		}

		values = append(values, string(decoded))
	}

	return values, nil
}

// askJSON asks once, for the json copied from the page ("Copy json" gives it in one line). Not echoed.
// A json pasted in many lines (selected in the editor by hand) is accepted too: lines are read until
// they form a complete json. Anything what doesn't start with "{" is refused straight away.
// The same rule as everywhere: default mode doesn't accept empty password (asks again).
func askJSON(a Args, input *bufio.Reader, output io.Writer, setPaste func(on bool)) ([]string, error) {
	for {
		fmt.Fprint(output, "  paste the json copied from the page (not echoed), then Enter: ")

		setPaste(true)

		values, err := readPasted(a.Fields, input)

		setPaste(false)

		// Enter of the user was not echoed
		fmt.Fprintln(output)

		if err != nil {
			return nil, err
		}

		if a.Mode == ModePlain && values[0] == "" {
			fmt.Fprintln(output, "cliauth: empty password - try again")

			continue
		}

		return values, nil
	}
}

// size of what can be pasted, far above any real json with a few values
const maxPasted = 1024 * 1024

func readPasted(fields []string, input *bufio.Reader) ([]string, error) {
	text := ""

	for {
		line, err := input.ReadString('\n')

		text += line

		trimmed := strings.TrimSpace(text)

		// end of input without anything typed (Ctrl+D, closed terminal)
		if err != nil && trimmed == "" {
			return nil, errors.New("the terminal was closed before the json was provided")
		}

		// Enter pressed before pasting anything: keep waiting
		if trimmed == "" {
			text = ""

			continue
		}

		if !strings.HasPrefix(trimmed, "{") {
			return nil, errors.New("what was pasted is not the json from the page (it should start with {)")
		}

		values, parseErr := parsePasted(trimmed, fields)

		if parseErr == nil {
			return values, nil
		}

		// not the whole json yet (pasted in many lines): read the next line
		var syntax *json.SyntaxError

		incomplete := errors.As(parseErr, &syntax) && strings.Contains(parseErr.Error(), "unexpected end of JSON input")

		if !incomplete || err != nil || len(text) > maxPasted {
			return nil, fmt.Errorf("can't read the pasted json: %w", parseErr)
		}
	}
}
