package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testBase = "https://example.com"

// address of the listener and the state, taken from the url the browser would open:
// <page>#<port>.<state>.<fields>
func parseTarget(target string) (string, string) {
	hash := target[strings.Index(target, "#")+1:]

	parts := strings.SplitN(hash, ".", 3)

	return "http://127.0.0.1:" + parts[0], parts[1]
}

// listen runs the listener and plays the role of the browser with given client function
// (it gets the address of the listener and the state, as the page does from the hash).
// Returns what runListener returned and the url which would be opened in the browser.
func listen(t *testing.T, argv []string, html string, client func(address string, state string) error) ([]string, string, error) {
	t.Helper()

	a, err := parseArgs(argv)

	if err != nil {
		t.Fatalf("parseArgs: unexpected error: %v", err)
	}

	clientDone := make(chan error, 1)

	opened := ""

	values, err := runListener(a, testBase, testBase, html, io.Discard, func(target string) {
		opened = target

		address, state := parseTarget(target)

		go func() {
			clientDone <- client(address, state)
		}()
	})

	select {
	case clientErr := <-clientDone:
		if clientErr != nil {
			t.Errorf("client: %v", clientErr)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("client didn't finish")
	}

	return values, opened, err
}

func post(address string, form url.Values) (int, string, error) {
	res, err := http.PostForm(address+"/", form)

	if err != nil {
		return 0, "", err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)

	return res.StatusCode, string(body), err
}

func TestListenerDeliversJSON(t *testing.T) {
	argv := []string{"?p=a&s=b#own", "--timeout", "5", "--json", "username", "password"}

	values, opened, err := listen(t, argv, "<h2>custom html</h2>", func(address string, state string) error {
		// html for the page
		res, err := http.Get(address + "/html?state=" + state)

		if err != nil {
			return err
		}

		body, _ := io.ReadAll(res.Body)

		res.Body.Close()

		if string(body) != "<h2>custom html</h2>" {
			return fmt.Errorf("GET /html: got body >%s<", body)
		}

		if origin := res.Header.Get("Access-Control-Allow-Origin"); origin != testBase {
			return fmt.Errorf("GET /html: Access-Control-Allow-Origin >%s<", origin)
		}

		// html is not given without the state
		res, err = http.Get(address + "/html?state=wrong")

		if err != nil {
			return err
		}

		res.Body.Close()

		if res.StatusCode != http.StatusForbidden {
			return fmt.Errorf("GET /html with wrong state: status %d", res.StatusCode)
		}

		// wrong state is rejected and the listener keeps waiting
		status, _, err := post(address, url.Values{"state": {"wrong"}, "username": {"x"}, "password": {"y"}})

		if err != nil {
			return err
		}

		if status != http.StatusForbidden {
			return fmt.Errorf("POST with wrong state: status %d", status)
		}

		status, body2, err := post(address, url.Values{"state": {state}, "username": {"admin"}, "password": {"it's"}})

		if err != nil {
			return err
		}

		if status != http.StatusOK {
			return fmt.Errorf("POST: status %d", status)
		}

		// fallback path: the response sends the browser back to the page with #delivered
		// json.Marshal writes & as \u0026 (so nothing of the url can end the <script> tag), for js it is the same string
		if !strings.Contains(body2, `location.replace("https://example.com/auth.html?p=a\u0026s=b#delivered")`) {
			return fmt.Errorf("POST: body without redirect to #delivered: >%s<", body2)
		}

		return nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(values) != 2 || values[0] != "admin" || values[1] != "it's" {
		t.Errorf("got values %v", values)
	}

	if !regexp.MustCompile(`^https://example\.com/auth\.html\?p=a&s=b#\d+\.[0-9a-f]{32}\.username,password/own$`).MatchString(opened) {
		t.Errorf("unexpected url for the browser >%s<", opened)
	}
}

func TestListenerPlainRejectsEmptyPassword(t *testing.T) {
	values, _, err := listen(t, []string{"?a=b", "--timeout", "5"}, "", func(address string, state string) error {
		status, _, err := post(address, url.Values{"state": {state}, "password": {""}})

		if err != nil {
			return err
		}

		if status != http.StatusBadRequest {
			return fmt.Errorf("POST with empty password: status %d", status)
		}

		status, _, err = post(address, url.Values{"state": {state}, "password": {"secret"}})

		if err != nil {
			return err
		}

		if status != http.StatusOK {
			return fmt.Errorf("POST: status %d", status)
		}

		return nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(values) != 1 || values[0] != "secret" {
		t.Errorf("got values %v", values)
	}
}

func TestListenerPreflightAndMethods(t *testing.T) {
	_, _, err := listen(t, []string{"?a=b", "--timeout", "5"}, "", func(address string, state string) error {
		req, err := http.NewRequest(http.MethodOptions, address+"/", nil)

		if err != nil {
			return err
		}

		req.Header.Set("Access-Control-Request-Headers", "x-custom")

		res, err := http.DefaultClient.Do(req)

		if err != nil {
			return err
		}

		res.Body.Close()

		if res.StatusCode != http.StatusNoContent {
			return fmt.Errorf("OPTIONS: status %d", res.StatusCode)
		}

		expected := map[string]string{
			"Access-Control-Allow-Origin":          testBase,
			"Access-Control-Allow-Headers":         "x-custom",
			"Access-Control-Allow-Private-Network": "true",
		}

		for name, want := range expected {
			if got := res.Header.Get(name); got != want {
				return fmt.Errorf("OPTIONS: header %s is >%s<, should be >%s<", name, got, want)
			}
		}

		res, err = http.Get(address + "/")

		if err != nil {
			return err
		}

		res.Body.Close()

		if res.StatusCode != http.StatusMethodNotAllowed {
			return fmt.Errorf("GET /: status %d", res.StatusCode)
		}

		_, _, err = post(address, url.Values{"state": {state}, "password": {"x"}})

		return err
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// the tab closed before the values were sent: GET /wait is cancelled by the browser
func TestListenerTabClosed(t *testing.T) {
	values, _, err := listen(t, []string{"?a=b", "--timeout", "5"}, "", func(address string, state string) error {
		res, err := http.Get(address + "/wait?state=" + state)

		if err != nil {
			return err
		}

		buffer := make([]byte, len("waiting\n"))

		if _, err := io.ReadFull(res.Body, buffer); err != nil {
			return fmt.Errorf("GET /wait: can't read the first bytes: %v", err)
		}

		if string(buffer) != "waiting\n" {
			return fmt.Errorf("GET /wait: got >%s<", buffer)
		}

		// not read to the end: closing it closes the connection, as closing the tab does
		return res.Body.Close()
	})

	if err == nil || !strings.Contains(err.Error(), "the tab of the browser was closed") {
		t.Errorf("expected error about closed tab, got values %v error %v", values, err)
	}
}

// closing the tab after the values were sent is not an error
func TestListenerTabClosedAfterDelivery(t *testing.T) {
	values, _, err := listen(t, []string{"?a=b", "--timeout", "5"}, "", func(address string, state string) error {
		res, err := http.Get(address + "/wait?state=" + state)

		if err != nil {
			return err
		}

		defer res.Body.Close()

		_, _, err = post(address, url.Values{"state": {state}, "password": {"secret"}})

		return err
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(values) != 1 || values[0] != "secret" {
		t.Errorf("got values %v", values)
	}
}

func TestListenerTimeout(t *testing.T) {
	_, _, err := listen(t, []string{"?a=b", "--timeout", "1"}, "", func(address string, state string) error {
		return nil
	})

	if err == nil || !strings.Contains(err.Error(), "timeout: no values received in 1 sec") {
		t.Errorf("expected timeout, got %v", err)
	}
}
