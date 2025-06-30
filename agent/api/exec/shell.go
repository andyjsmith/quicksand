package exec

import (
	"context"
	"encoding/binary"
	"log/slog"
	"net/http"
	"time"

	"github.com/andyjsmith/quicksand/agent/api"
	"github.com/aymanbagabas/go-pty"
	"github.com/gorilla/websocket"
)

type MsgType uint8

const (
	MsgTypeUndefined MsgType = 0
	MsgTypeMessage   MsgType = 1
	MsgTypeResize    MsgType = 2
)

type MsgResize struct {
	Cols uint16
	Rows uint16
}

var upgrader = websocket.Upgrader{}

func Shell(w http.ResponseWriter, r *http.Request) {
	slog.Debug("exec/shell received")
	// Upgrade to Websocket
	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		api.ErrorResponse(w, r, err, http.StatusBadRequest, "Could not upgrade to websocket")
		slog.Error(err.Error())
		return
	}
	defer func() {
		_ = wsConn.WriteControl(websocket.CloseMessage, []byte{}, time.Now().Add(time.Second))
		_ = wsConn.Close()
	}()
	slog.Debug("Upgraded to websocket: " + wsConn.RemoteAddr().String())

	// Create new PTY
	ptmx, err := pty.New()
	if err != nil {
		slog.Error(err.Error())
		_ = wsConn.WriteMessage(websocket.TextMessage, []byte(err.Error()))
		return
	}
	defer ptmx.Close()
	slog.Debug("Created PTY: " + ptmx.Name())

	// Start PTY
	c := ptmx.Command("bash")
	if err := c.Start(); err != nil {
		slog.Error(err.Error())
		wsConn.WriteMessage(websocket.TextMessage, []byte(err.Error()))
		return
	}
	slog.Debug("Started PTY command")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	exitChan := make(chan error, 1)

	// Server --> Agent (stdin)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				_, data, err := wsConn.ReadMessage()
				if err != nil {
					slog.Error("Read from websocket: " + err.Error())
					exitChan <- err
					return
				}
				switch MsgType(data[0]) {
				case MsgTypeMessage:
					_, err = ptmx.Write(data[1:])
					if err != nil {
						slog.Error("Write to PTY: " + err.Error())
						exitChan <- err
						return
					}
				case MsgTypeResize:
					var resize MsgResize
					_, err := binary.Decode(data[1:], binary.BigEndian, &resize)
					if err != nil {
						slog.Error("Decode resize from websocket: " + err.Error())
						continue
					}

					slog.Debug("Resizing PTY", "cols", resize.Cols, "rows", resize.Rows)

					err = ptmx.Resize(int(resize.Cols), int(resize.Rows))
					if err != nil {
						slog.Error("Resize PTY: " + err.Error())
					}
				default:
					slog.Error("Unsupported message type", "type", data[0])
				}
			}
		}
	}()

	// Agent --> Server (stdout)
	go func() {
		buf := make([]byte, 1024)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := ptmx.Read(buf)
				if err != nil {
					slog.Error("Read from PTY: " + err.Error())
					exitChan <- err
					return
				}
				err = wsConn.WriteMessage(websocket.BinaryMessage, buf[:n])
				if err != nil {
					slog.Error("Write to websocket: " + err.Error())
					exitChan <- err
					return
				}
			}
		}
	}()

	// Wait for exit
	go func() {
		err = c.Wait()
		if err != nil {
			slog.Error("Wait error: " + err.Error())
		}
		slog.Debug("PTY exited")
		exitChan <- err
	}()

	err = <-exitChan
	if err != nil {
		slog.Debug("Shell terminated: " + err.Error())
	} else {
		slog.Debug("Shell terminated")
	}
}
