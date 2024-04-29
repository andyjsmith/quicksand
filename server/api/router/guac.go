package router

import (
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"

	"github.com/wwt/guac"
)

type GuacServer struct {
	Server    *guac.Server
	WSServer  *guac.WebsocketServer
	Sessions  *guac.MemorySessionStore
	GuacdAddr string
}

func NewGuacServer(guacdAddr string) *GuacServer {
	gs := GuacServer{
		Sessions:  guac.NewMemorySessionStore(),
		GuacdAddr: guacdAddr,
	}

	gs.Server = guac.NewServer(gs.guacConnect)
	gs.WSServer = guac.NewWebsocketServer(gs.guacConnect)

	gs.WSServer.OnConnect = gs.Sessions.Add
	gs.WSServer.OnDisconnect = gs.Sessions.Delete

	return &gs
}

func (gs *GuacServer) guacConnect(request *http.Request) (guac.Tunnel, error) {
	slog.Info("Connecting to guacd")
	config := guac.NewGuacamoleConfiguration()

	var query url.Values
	if request.URL.RawQuery == "connect" {
		// http tunnel uses the body to pass parameters
		data, err := io.ReadAll(request.Body)
		if err != nil {
			slog.Error("Failed to read body ", err)
			return nil, err
		}
		_ = request.Body.Close()
		queryString := string(data)
		query, err = url.ParseQuery(queryString)
		if err != nil {
			slog.Error("Failed to parse body query ", err)
			return nil, err
		}
		slog.Debug("body:", queryString, query)
	} else {
		query = request.URL.Query()
	}

	config.Protocol = query.Get("scheme")
	slog.Debug("Protocol: " + config.Protocol)
	config.Parameters = map[string]string{}
	for k, v := range query {
		config.Parameters[k] = v[0]
	}

	var err error
	if query.Get("width") != "" {
		config.OptimalScreenHeight, err = strconv.Atoi(query.Get("width"))
		if err != nil || config.OptimalScreenHeight == 0 {
			slog.Error("Invalid height")
			config.OptimalScreenHeight = 600
		}
	}
	if query.Get("height") != "" {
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
		slog.Error("error resolving guacd address", err)
		return nil, err
	}

	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		slog.Error("error while connecting to guacd", err)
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
