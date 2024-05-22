package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/wwt/guac"
)

type GuacServer struct {
	Server    *guac.Server
	WSServer  *guac.WebsocketServer
	Sessions  *guac.MemorySessionStore
	GuacdAddr string
	Api       *API
}

func (a *API) NewGuacServer() *GuacServer {
	gs := GuacServer{
		Sessions:  guac.NewMemorySessionStore(),
		GuacdAddr: a.GuacdAddr,
		Api:       a,
	}

	gs.Server = guac.NewServer(func(r *http.Request) (guac.Tunnel, error) {
		return nil, errors.New("HTTP not implemented, use websocket")
	})
	gs.WSServer = guac.NewWebsocketServer(gs.guacConnect)

	gs.WSServer.OnConnect = gs.Sessions.Add
	gs.WSServer.OnDisconnect = gs.Sessions.Delete

	return &gs
}

func (gs *GuacServer) guacConnect(request *http.Request) (guac.Tunnel, error) {
	slog.Info("Connecting to guacd")
	config := guac.NewGuacamoleConfiguration()
	query := request.URL.Query()

	// Get deployment ID from URL
	deploymentId := query.Get("deployment")
	if deploymentId == "" {
		slog.Error("No deployment ID")
		return nil, errors.New("no deployment ID")
	}

	// Convert deployment ID to int
	deploymentIdNum, err := strconv.ParseInt(deploymentId, 10, 64)
	if err != nil {
		slog.Error("Failed to parse deployment ID, " + err.Error())
		return nil, errors.New("failed to parse deployment ID")
	}

	// Get deployment from DB
	deployment, err := gs.Api.DB.GetDeployment(request.Context(), deploymentIdNum)
	if err != nil {
		slog.Error("Failed to get deployment, " + err.Error())
		return nil, errors.New("failed to get deployment")
	}

	// Get template from DB
	template, err := gs.Api.DB.GetTemplate(request.Context(), deployment.TemplateID)
	if err != nil {
		slog.Error("Failed to get template, " + err.Error())
		return nil, errors.New("failed to get template")
	}

	// Make sure template has a network interface
	if !template.Iface.Valid {
		slog.Error("No valid network interface")
		return nil, errors.New("no valid network interface")
	}

	// Get IP from Proxmoxfor deployment
	ip, err := gs.Api.ProxClient.GetIPAddress(int(deployment.Vmid), template.Iface.String)
	if err != nil {
		slog.Error("Failed to get IP address from interface '" + template.Iface.String + "', " + err.Error())
		return nil, errors.New("failed to get IP address")
	}

	config.Protocol = "rdp" // TODO
	config.Parameters = map[string]string{}

	config.Parameters["hostname"] = ip
	config.Parameters["port"] = "3389"
	config.Parameters["ignore-cert"] = "true"
	config.Parameters["username"] = "Andy" // TOOD
	config.Parameters["password"] = "*"    // TODO
	config.Parameters["resize-method"] = "display-update"
	config.Parameters["enable-desktop-composition"] = "true"
	config.Parameters["enable-font-smoothing"] = "true"
	config.Parameters["enable-full-window-drag"] = "true"
	config.Parameters["enable-theming"] = "true"
	config.Parameters["enable-wallpaper"] = "true"

	if query.Get("width") != "" {
		config.Parameters["width"] = query.Get("width")
		config.OptimalScreenHeight, err = strconv.Atoi(query.Get("width"))
		if err != nil || config.OptimalScreenHeight == 0 {
			slog.Error("Invalid height")
			config.OptimalScreenHeight = 600
		}
	}
	if query.Get("height") != "" {
		config.Parameters["height"] = query.Get("height")
		config.OptimalScreenWidth, err = strconv.Atoi(query.Get("height"))
		if err != nil || config.OptimalScreenWidth == 0 {
			slog.Error("Invalid width")
			config.OptimalScreenWidth = 800
		}
	}
	config.AudioMimetypes = []string{"audio/L16", "rate=44100", "channels=2"}

	slog.Debug("Connecting to guacd")
	addr, err := net.ResolveTCPAddr("tcp", gs.GuacdAddr)
	if err != nil {
		slog.Error("error resolving guacd address " + err.Error())
		return nil, err
	}

	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		slog.Error("error while connecting to guacd " + err.Error())
		return nil, err
	}

	stream := guac.NewStream(conn, guac.SocketTimeout)

	slog.Debug("Connected to guacd")
	if request.URL.Query().Get("uuid") != "" {
		config.ConnectionID = request.URL.Query().Get("uuid")
	}

	err = stream.Handshake(config)
	if err != nil {
		return nil, err
	}

	slog.Debug("Socket configured")
	return guac.NewSimpleTunnel(stream), nil
}

func (gs *GuacServer) HandleSessions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	gs.Sessions.RLock()
	defer gs.Sessions.RUnlock()

	type ConnIds struct {
		Uuid string `json:"uuid"`
		Num  int    `json:"num"`
	}

	connIds := make([]*ConnIds, len(gs.Sessions.ConnIds))

	i := 0
	for id, num := range gs.Sessions.ConnIds {
		connIds[i] = &ConnIds{
			Uuid: id,
			Num:  num,
		}
	}

	if err := json.NewEncoder(w).Encode(connIds); err != nil {
		slog.Error(err.Error())
	}
}
