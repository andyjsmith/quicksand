package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWaitShell(t *testing.T) {
	const (
		booting   = `{"id":"x","name":"vm1","state":"ready","power":"running","agent":{"status":"unreachable"}}`
		connected = `{"id":"x","name":"vm1","state":"ready","power":"running","agent":{"status":"connected"}}`
	)
	for _, tc := range []struct {
		name    string
		views   []string // successive answers; the last one repeats
		timeout time.Duration
		polls   int
		err     string
	}{
		{"waits for the agent", []string{booting, connected}, time.Minute, 2, ""},
		{"already up", []string{connected}, time.Minute, 1, ""},
		{"serial only", []string{`{"name":"vm1","power":"running","serial":true}`}, time.Minute, 1, ""},
		{"no shell at all", []string{`{"name":"vm1","power":"running"}`}, time.Minute, 1, "neither an agent nor a serial console"},
		{"stopped", []string{`{"name":"vm1","power":"stopped","agent":{"status":"unreachable"}}`}, time.Minute, 1, "stopped before"},
		{"timeout", []string{booting}, -1, 1, "didn't answer"},
		{"timeout with serial", []string{`{"name":"vm1","power":"running","serial":true,"agent":{"status":"unreachable"}}`}, -1, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			polls := 0
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(tc.views[min(polls, len(tc.views)-1)]))
				polls++
			}))
			defer srv.Close()
			c := newClient(settings{Server: srv.URL, Token: "qst_test", Fingerprint: certFingerprint(srv.Certificate().Raw)})
			_, err := waitShell(c, vm{ID: "x", Name: "vm1"}, tc.timeout)
			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("waitShell: %v, want %q", err, tc.err)
			}
			if polls != tc.polls {
				t.Errorf("polled %d times, want %d", polls, tc.polls)
			}
		})
	}
}

func TestDeployShellNeedsWait(t *testing.T) {
	for _, flag := range []string{"-s", "--shell"} {
		err := newApp().Run(context.Background(), []string{"qs", "deploy", flag, "--no-wait", "debian"})
		if err == nil || !strings.Contains(err.Error(), "--no-wait") {
			t.Errorf("qs deploy %s --no-wait: %v", flag, err)
		}
	}
}
