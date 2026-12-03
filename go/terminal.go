package main

import (
	"bufio"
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
//  2. asks for each field, one by one
//
// Input is the terminal itself (/dev/tty), not stdin: stdin might be the html for --html or a pipe
// and stdout is usually captured by $(...). Where there is no /dev/tty (windows, no terminal at all)
// stdin is used - then typed secrets are echoed.
func runTerminal(a Args, page string, item string, regex string, stderr io.Writer) ([]string, error) {
	var input io.Reader = os.Stdin

	setEcho := func(on bool) {}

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
	} else if a.HTML {
		return nil, errors.New("CLIAUTH_NO_BROWSER=true needs a terminal to ask for the values: can't open /dev/tty and stdin is taken by --html")
	}

	// Ctrl+C while a secret is typed would leave the terminal without echo
	interrupted := make(chan os.Signal, 1)

	signal.Notify(interrupted, os.Interrupt)

	defer signal.Stop(interrupted)

	go func() {
		<-interrupted

		setEcho(true)

		fmt.Fprintln(stderr, "\ncliauth error: cancelled with Ctrl+C")

		os.Exit(1)
	}()

	fmt.Fprintf(stderr, `
cliauth: CLIAUTH_NO_BROWSER=true - terminal mode: no listener, no browser

  open this url in any browser with Bitwarden (also on another machine): it shows the fields below,
  Bitwarden fills them in and each value has a "Copy" button - nothing is sent anywhere from that page

    %s

  login item in Bitwarden:
    name:                             %s
    URI (match: Regular expression):  %s

  provide the values (Ctrl+C to cancel):

`, page, item, regex)

	values, err := askFields(a, bufio.NewReader(input), stderr, setEcho)

	if err != nil {
		return nil, err
	}

	fmt.Fprintln(stderr)

	return values, nil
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
