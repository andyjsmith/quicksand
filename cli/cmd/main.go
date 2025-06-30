package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/websocket"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

func main() {
	cmd := &cli.Command{
		Commands: []*cli.Command{
			{
				Name: "connect",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "deployment"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					deployment := cmd.StringArg("deployment")
					fmt.Println("deployment:", deployment)

					return openPty()
				},
			},
		},
	}

	err := cmd.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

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

func sendPtyResize(w, h int, conn *websocket.Conn) {
	resizeMsg := MsgResize{
		Cols: uint16(w),
		Rows: uint16(h),
	}
	sizeBuf := make([]byte, 1+binary.Size(resizeMsg))
	sizeBuf[0] = byte(MsgTypeResize)
	_, err := binary.Encode(sizeBuf[1:], binary.BigEndian, resizeMsg)
	if err != nil {
		log.Fatal(err)
	}

	err = conn.WriteMessage(websocket.BinaryMessage, sizeBuf)
	if err != nil {
		log.Fatal(err)
	}
}

func openPty() error {
	// Set stdin in raw mode.
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }() // Best effort.

	// Handle Ctrl+C to restore terminal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		_ = term.Restore(int(os.Stdin.Fd()), oldState)
		os.Exit(0)
	}()

	// Connect to server
	conn, _, err := websocket.DefaultDialer.Dial("ws://192.168.200.50:8081/api/v1/deployments/0b6a2cec-9417-4a4f-866e-8952bd6cff10/agent/exec/shell", nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Handle pty size.
	resizeCh := make(chan os.Signal, 1)
	registerSizeChangeHandler(resizeCh)
	handlePtyResizes := createPtyResizeFunc(conn, resizeCh)
	go handlePtyResizes()
	defer func() { signal.Stop(resizeCh); close(resizeCh) }() // Cleanup signals when done

	// Send stdin to server
	go func() {
		buf := make([]byte, 1024)
		for {
			buf[0] = byte(MsgTypeMessage)
			n, err := os.Stdin.Read(buf[1:])
			if err != nil {
				break
			}
			err = conn.WriteMessage(websocket.BinaryMessage, buf[:n+1])
			if err != nil {
				panic(err)
			}
		}
	}()

	// Read stdout from server
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
				return nil
			}
			return err
		}
		os.Stdout.Write(msg)
	}
	return nil
}
