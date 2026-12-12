package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestRunTemporary(t *testing.T) {
	ended := func(code int, err error) func() (int, error) {
		return func() (int, error) { return code, err }
	}
	for _, tc := range []struct {
		name      string
		session   func() (int, error) // nil for one that only a signal ends
		status    int                 // of the DELETE
		destroyed bool
		code      int
		err       string
	}{
		{"exit", ended(0, nil), 204, true, 0, ""},
		{"exit code", ended(3, nil), 204, true, 3, ""},
		{"failed to boot", ended(0, errors.New("no boot")), 204, true, 0, "no boot"},
		{"interrupted", nil, 204, true, 0, "interrupted"},
		{"cut off", ended(0, fmt.Errorf("%w: %w", errDisconnected, io.ErrClosedPipe)), 204, false, 0, "vm1 was kept"},
		{"already gone", ended(0, nil), 404, true, 0, ""},
		{"destroy fails", ended(0, nil), 500, true, 0, "couldn't destroy vm1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.Method+" "+r.URL.Path)
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()
			c := newClient(settings{Server: srv.URL, Token: "qst_test", Fingerprint: certFingerprint(srv.Certificate().Raw)})
			signals := make(chan os.Signal, 1)
			session := tc.session
			if session == nil {
				signals <- os.Interrupt
				session = func() (int, error) { select {} }
			}
			code, err := runTemporary(c, vm{ID: "x", Name: "vm1"}, signals, session)
			if code != tc.code || tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("runTemporary = %d, %v; want %d, %q", code, err, tc.code, tc.err)
			}
			want := ""
			if tc.destroyed {
				want = "DELETE /api/vms/x"
			}
			if got := strings.Join(requests, ","); got != want {
				t.Errorf("requests %q, want %q", got, want)
			}
		})
	}
}

func TestDeployRmNeedsShell(t *testing.T) {
	err := newApp().Run(context.Background(), []string{"qs", "deploy", "--rm", "debian"})
	if err == nil || !strings.Contains(err.Error(), "--shell") {
		t.Errorf("qs deploy --rm: %v", err)
	}
}
