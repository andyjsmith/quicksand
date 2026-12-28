package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/andyjsmith/slipstream/bridge"
	"github.com/coder/websocket"

	"quicksand/internal/auth"
	"quicksand/internal/console"
	"quicksand/internal/pve"
	"quicksand/internal/store"
)

type createConsoleRequest struct {
	Protocol console.Protocol `json:"protocol"`
}

type createConsoleResponse struct {
	ID       string           `json:"id"`
	Protocol console.Protocol `json:"protocol"`
	Password string           `json:"password"`
	Title    string           `json:"title"`
	// Path is the websocket path the browser client connects to.
	Path string `json:"path"`
	// Clipboard is whether Slipstream should share the guest's clipboard,
	// through spice-vdagent there. The Quicksand agent does it better where
	// there is one.
	Clipboard bool `json:"clipboard,omitempty"`
}

func (s *Server) handleCreateConsole(w http.ResponseWriter, r *http.Request) {
	vm, ok := s.ownedVM(w, r)
	if !ok {
		return
	}
	var req createConsoleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	auditDetail(r, "%s", req.Protocol)
	if vm.State != store.VMReady {
		writeError(w, http.StatusConflict, errors.New("the VM is not ready"))
		return
	}
	view := s.vms.View(r.Context(), vm)
	if view.Power != "running" {
		writeError(w, http.StatusConflict, errors.New("the VM is not running"))
		return
	}
	supported := false
	for _, p := range view.Consoles {
		supported = supported || p == req.Protocol
	}
	if !supported {
		writeError(w, http.StatusBadRequest, errors.New("this VM doesn't support that console protocol"))
		return
	}

	owner := auth.FromContext(r.Context()).ID
	var sess *console.Session
	switch req.Protocol {
	case console.Spice:
		t, err := s.pve.SpiceProxy(r.Context(), vm.Node, vm.VMID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		dial := func(ctx context.Context) (console.Upstream, error) {
			return stream(pve.DialSpice(ctx, t))
		}
		sess = s.consoles.Create(owner, console.Spice, t.Password, vm.Name, 0, s.inUse(vm.ID, dial))
	case console.VNC:
		t, err := s.pve.VNCProxy(r.Context(), vm.Node, vm.VMID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		node, vmid := vm.Node, vm.VMID
		dial := func(ctx context.Context) (console.Upstream, error) {
			return stream(s.pve.DialVNC(ctx, node, vmid, t))
		}
		// vncproxy serves exactly one connection.
		sess = s.consoles.Create(owner, console.VNC, t.Password, vm.Name, 1, s.inUse(vm.ID, dial))
	case console.Slipstream:
		node, vmid := vm.Node, vm.VMID
		dial := func(ctx context.Context) (console.Upstream, error) {
			conn, err := s.pve.DialSlipstream(ctx, node, vmid)
			if err != nil {
				return nil, err
			}
			return conn, nil
		}
		// The server logs in, so there is no password for the browser.
		sess = s.consoles.Create(owner, console.Slipstream, "", vm.Name, 1, s.inUse(vm.ID, dial))
	}
	slog.Info("console session created", "vm", vm.ID, "vmid", strconv.Itoa(vm.VMID), "protocol", req.Protocol)
	writeJSON(w, http.StatusCreated, createConsoleResponse{
		ID:        sess.ID,
		Protocol:  sess.Protocol,
		Password:  sess.Password,
		Title:     sess.Title,
		Path:      "/api/console/" + sess.ID + "/ws",
		Clipboard: req.Protocol == console.Slipstream && view.Agent == nil,
	})
}

func stream(conn net.Conn, err error) (console.Upstream, error) {
	if err != nil {
		return nil, err
	}
	return console.Stream{Conn: conn}, nil
}

// inUse wraps a console's dialer so the VM counts as in use while its
// connections are open.
func (s *Server) inUse(vmID string, dial console.Dialer) console.Dialer {
	return func(ctx context.Context) (console.Upstream, error) {
		conn, err := dial(ctx)
		if err != nil {
			return nil, err
		}
		return &usedUpstream{Upstream: conn, done: s.vms.Use(vmID)}, nil
	}
}

// usedUpstream is a connection that marks its VM as no longer in use (through
// done) when it ends.
type usedUpstream struct {
	console.Upstream
	done func()
}

func (u *usedUpstream) Serve(ctx context.Context, ws *websocket.Conn) {
	defer u.done()
	u.Upstream.Serve(ctx, ws)
}

func (u *usedUpstream) Close() error {
	u.done()
	return u.Upstream.Close()
}

func (s *Server) handleConsoleWS(w http.ResponseWriter, r *http.Request) {
	// Dial upstream before accepting so failures surface as HTTP errors.
	dialCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	sess, upstream, err := s.consoles.Open(dialCtx, r.PathValue("id"), auth.FromContext(r.Context()).ID)
	cancel()
	switch {
	case errors.Is(err, console.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
		return
	case errors.Is(err, console.ErrExhausted):
		writeError(w, http.StatusConflict, err)
		return
	case err != nil:
		slog.Warn("console upstream dial failed", "protocol", sess.Protocol, "err", err)
		if sess.Protocol == console.Slipstream {
			// Browsers don't show a page why a websocket was refused, and
			// here the reason is worth telling (another version, say).
			if ws, err2 := websocket.Accept(w, r, nil); err2 == nil {
				ws.Close(bridge.CloseStatus(err))
			}
			return
		}
		writeError(w, http.StatusBadGateway, err)
		return
	}

	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"binary"}})
	if err != nil {
		upstream.Close()
		return
	}
	ws.SetReadLimit(-1)
	started := time.Now()
	upstream.Serve(r.Context(), ws)
	slog.Debug("console connection closed", "protocol", sess.Protocol, "duration", time.Since(started))
}
