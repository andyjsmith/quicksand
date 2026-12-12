package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// catchSignals delivers the signals that would end qs (Ctrl-C, or its
// terminal closing) to a channel instead, until stop is called. Output to a
// closed pipe is ignored meanwhile, rather than ending qs.
func catchSignals() (signals <-chan os.Signal, stop func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	signal.Ignore(syscall.SIGPIPE)
	return ch, func() {
		signal.Stop(ch)
		signal.Reset(syscall.SIGPIPE)
	}
}

// runTemporary runs a session in a VM and destroys the VM when it ends,
// fails or is interrupted by a signal. Only a VM whose shell was cut off is
// kept: you didn't leave it, and may have work in it.
func runTemporary(c *client, v vm, signals <-chan os.Signal, session func() (int, error)) (int, error) {
	stdin := int(os.Stdin.Fd())
	state, stateErr := term.GetState(stdin)

	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		code, err := session()
		done <- result{code, err}
	}()
	var r result
	select {
	case r = <-done:
	case <-signals:
		// The session is abandoned, perhaps with the terminal in raw mode.
		if stateErr == nil {
			term.Restore(stdin, state)
		}
		r.err = errors.New("interrupted")
	}
	if errors.Is(r.err, errDisconnected) {
		return 0, fmt.Errorf("%w; %s was kept: reconnect with \"qs shell %s\", or remove it with \"qs destroy %s\"", r.err, v.Name, v.Name, v.Name)
	}

	derr := c.do("DELETE", "/api/vms/"+url.PathEscape(v.ID), nil, nil)
	var ae *apiError
	if errors.As(derr, &ae) && ae.Status == http.StatusNotFound {
		derr = nil // already gone
	}
	if derr != nil {
		return 0, errors.Join(r.err, fmt.Errorf("couldn't destroy %s, so it still exists: %w", v.Name, derr))
	}
	fmt.Fprintf(os.Stderr, "Destroying %s.\n", v.Name)
	return r.code, r.err
}
