package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync/atomic"
	"time"
)

// the page sends only few short values
const maxBodyBytes = 64 * 1024

// result of waiting for the browser: the values or the reason why there are none
type result struct {
	values []string
	err    error
}

// listener is the temporary http server on 127.0.0.1 the landing page talks to:
//
//	OPTIONS *                  CORS preflight (also Chrome "Private Network Access")
//	GET  /html?state=<state>   html passed through stdin (--html), shown by the page above the fields
//	GET  /wait?state=<state>   never finished response: its end tells each side that the other is gone
//	POST /                     the values + state
type listener struct {
	args Args
	// origin of the landing page: the only origin allowed (CORS) to read responses of the listener
	origin string
	// where the browser is sent back after regular form POST
	delivered string
	html      string
	// one-time secret: only the page opened by this process knows it
	state  string
	stderr io.Writer
	done   chan result
	// closed when the listener is about to stop, releases GET /wait
	closing chan struct{}
	// true: correct values were received - closing of the tab after that is expected, not an error
	ok atomic.Bool
}

func logf(stderr io.Writer, format string, args ...any) {
	fmt.Fprintf(stderr, "cliauth: "+format+"\n", args...)
}

func randomState() (string, error) {
	buffer := make([]byte, 16)

	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("can't generate random state: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}

func (l *listener) respond(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	w.Header().Set("Access-Control-Allow-Origin", l.origin)

	w.WriteHeader(status)

	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>cliauth</title><body style="font-family: sans-serif"><h3>%s</h3>`, text)
}

func (l *listener) validState(given string) bool {
	return subtle.ConstantTimeCompare([]byte(given), []byte(l.state)) == 1
}

// never blocks: there is always room for the first results and only the first one is used
func (l *listener) finish(r result) {
	select {
	case l.done <- r:
	default:
	}
}

func (l *listener) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS preflight. Needed when the landing page is hosted on public https domain (e.g. github pages):
	// browsers can ask with OPTIONS before a request from public site to local address.
	// "Access-Control-Allow-Private-Network" is the answer for Chrome "Private Network Access" preflight.
	if r.Method == http.MethodOptions {
		headers := r.Header.Get("Access-Control-Request-Headers")

		if headers == "" {
			headers = "content-type"
		}

		w.Header().Set("Access-Control-Allow-Origin", l.origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", headers)
		w.Header().Set("Access-Control-Allow-Private-Network", "true")
		w.Header().Set("Access-Control-Max-Age", "600")

		w.WriteHeader(http.StatusNoContent)

		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/html" {
		if l.validState(r.URL.Query().Get("state")) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")

			w.Header().Set("Access-Control-Allow-Origin", l.origin)

			_, _ = io.WriteString(w, l.html)
		} else {
			l.respond(w, http.StatusForbidden, "Wrong state - request rejected")
		}

		return
	}

	// The way both sides find out that the other one is gone. The response is started and never finished:
	//   - this process ends (Ctrl+C, timeout, kill): the page sees the end of the response and closes its tab
	//   - the tab is closed (or reloaded): the request is cancelled here and the process ends with an error
	if r.Method == http.MethodGet && r.URL.Path == "/wait" {
		if l.validState(r.URL.Query().Get("state")) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Access-Control-Allow-Origin", l.origin)
			w.Header().Set("Cache-Control", "no-store")

			// sent straight away, so fetch() in the page resolves and the page knows the connection is established
			_, _ = io.WriteString(w, "waiting\n")

			if flusher, isFlusher := w.(http.Flusher); isFlusher {
				flusher.Flush()
			}

			select {
			case <-r.Context().Done():
				if !l.ok.Load() {
					l.finish(result{err: errors.New("the tab of the browser was closed (or reloaded) before the values were sent")})
				}
			case <-l.closing:
			}
		} else {
			l.respond(w, http.StatusForbidden, "Wrong state - request rejected")
		}

		return
	}

	if r.Method != http.MethodPost {
		l.respond(w, http.StatusMethodNotAllowed, "Only POST is allowed")

		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	if err := r.ParseForm(); err != nil {
		l.respond(w, http.StatusBadRequest, "Can't read the values")

		return
	}

	if !l.validState(r.PostForm.Get("state")) {
		logf(l.stderr, "request with wrong state rejected")

		l.respond(w, http.StatusForbidden, "Wrong state - request rejected")

		return
	}

	values := make([]string, len(l.args.Fields))

	for i, field := range l.args.Fields {
		values[i] = r.PostForm.Get(field)
	}

	// in other modes empty values are allowed - it is up to the caller to validate them
	if l.args.Mode == ModePlain && values[0] == "" {
		l.respond(w, http.StatusBadRequest, "Empty password - go back and try again")

		return
	}

	l.ok.Store(true)

	// The body of this response is visible only in the fallback path: when the browser blocked fetch()
	// and the page sent the values with regular form POST (top level navigation). Then the browser shows
	// this response instead of auth.html, so we go back to auth.html with the hash "#delivered":
	// the page sees that hash and calls its own onDelivered().
	// json.Marshal escapes < > & - the url can't break out of the script tag
	target, _ := json.Marshal(l.delivered)

	l.respond(w, http.StatusOK, "Delivered to the CLI. You can close this tab.<script>location.replace("+string(target)+")</script>")

	if flusher, isFlusher := w.(http.Flusher); isFlusher {
		flusher.Flush()
	}

	l.finish(result{values: values})
}

// runListener starts the listener, calls open() with the url for the browser and waits for the values.
// Returns them, or an error: timeout, the tab closed, the port taken.
// open is a parameter to make it testable: tests play the role of the browser there.
// origin: <schema>://<host>[:<port>] of the landing page, base: origin + directory of auth.html (CLIAUTH_PATH).
func runListener(a Args, origin string, base string, html string, stderr io.Writer, open func(target string)) ([]string, error) {
	state, err := randomState()

	if err != nil {
		return nil, err
	}

	// port 0 = the system picks a free port itself, in the moment of binding: no collision possible.
	// Particular port (--port) taken by another server: binding fails, it is never shared or taken over.
	socket, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", a.Port))

	if err != nil {
		return nil, fmt.Errorf("listener failed: %w", err)
	}

	port := socket.Addr().(*net.TCPAddr).Port

	l := &listener{
		args:      a,
		origin:    origin,
		delivered: deliveredURL(base, a.Suffix),
		html:      html,
		state:     state,
		stderr:    stderr,
		done:      make(chan result, 4),
		closing:   make(chan struct{}),
	}

	server := &http.Server{Handler: l}

	go func() {
		// always ends with an error: http.ErrServerClosed after Shutdown() below
		_ = server.Serve(socket)
	}()

	target := targetURL(base, a.Suffix, port, state, a.Fields)

	logf(stderr, "listener launched on http://127.0.0.1:%d/ (timeout %d sec)", port, a.Timeout)

	// the url being opened is the last thing printed before waiting for the values, in reverse colors
	logf(stderr, "opening %s", paint(stderr, "7")(target))

	open(target)

	var res result

	select {
	case res = <-l.done:
	case <-time.After(time.Duration(a.Timeout) * time.Second):
		res = result{err: fmt.Errorf("timeout: no values received in %d sec", a.Timeout)}
	}

	// let the response for the page go out, then stop
	close(l.closing)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

	defer cancel()

	_ = server.Shutdown(ctx)

	logf(stderr, "listener on http://127.0.0.1:%d/ closed", port)

	return res.values, res.err
}

// openBrowser opens given url in the browser, without waiting for the browser process.
//
//	macOS:   open [-a <browser>] <url>
//	windows: rundll32 url.dll,FileProtocolHandler <url>   (or "<browser> <url>")
//	other:   xdg-open <url>                               (or "<browser> <url>")
func openBrowser(target string, browser string, stderr io.Writer) {
	var cmd *exec.Cmd

	switch {
	case runtime.GOOS == "darwin" && browser != "":
		cmd = exec.Command("open", "-a", browser, target)
	case runtime.GOOS == "darwin":
		cmd = exec.Command("open", target)
	case browser != "":
		cmd = exec.Command(browser, target)
	case runtime.GOOS == "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}

	// not fatal: the user can still open the url printed to stderr manually
	if err := cmd.Start(); err != nil {
		logf(stderr, "can't launch the browser (%s): %v - open the url above manually", cmd.Path, err)

		return
	}

	go func() {
		_ = cmd.Wait()
	}()
}
