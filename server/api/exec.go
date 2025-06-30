package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

func proxyMessages(src, dst *websocket.Conn, ctx context.Context, errCh chan error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msgType, msg, err := src.ReadMessage()
			if err != nil {
				closeMsg := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "peer closed connection")
				_ = dst.WriteMessage(websocket.CloseMessage, closeMsg)

				errCh <- err
				return
			}
			// Optionally log or transform message here
			err = dst.WriteMessage(msgType, msg)
			if err != nil {
				errCh <- err
				return
			}
		}
	}
}

func (api *API) OpenShell(w http.ResponseWriter, r *http.Request) {
	// Get ID and deployment
	_, deployment, err := api.getDeploymentAndTemplateFromURL(w, r)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "failed to get deployment")
		return
	}

	ipAddress, err := api.ProxClient.GetIPAddressForVMID(int(deployment.Vmid), deployment.Template.Iface)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "failed to get IP address")
		return
	}

	clientWS, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		ErrorResponse(w, r, err, http.StatusBadRequest, "Could not upgrade to websocket")
		return
	}
	defer clientWS.Close()

	ipAddress = "192.168.181.55:8082"
	agentWS, _, err := websocket.DefaultDialer.DialContext(r.Context(), "ws://"+ipAddress+"/api/v1/exec/shell", nil)
	if err != nil {
		slog.Error(err.Error())
		clientWS.WriteMessage(websocket.TextMessage, []byte(err.Error()))
		return
	}
	defer agentWS.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	exitChan := make(chan error, 2)

	// Agent --> Client (stdout)
	go proxyMessages(agentWS, clientWS, ctx, exitChan)
	// Client --> Agent (stdin)
	go proxyMessages(clientWS, agentWS, ctx, exitChan)

	if err = <-exitChan; err != nil {
		slog.Debug("Shell terminated: " + err.Error())
	} else {
		slog.Debug("Shell terminated")
	}
}
