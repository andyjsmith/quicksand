//go:build !windows

package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/websocket"
	"golang.org/x/term"
)

func registerSizeChangeHandler(ch chan os.Signal) {
	signal.Notify(ch, syscall.SIGWINCH)
}

func getTermSize() (int, int, error) {
	return term.GetSize(int(os.Stdin.Fd()))
}

// createPtyResizeFunc creates a function that resizes the term
func createPtyResizeFunc(ws *websocket.Conn, ch chan os.Signal) func() {
	w, h, err := getTermSize()
	if err != nil {
		log.Fatalf("error resizing pty: %s", err)
	}

	sendPtyResize(w, h, ws)

	return func() {
		for range ch {
			w, h, err := getTermSize()
			if err != nil {
				log.Fatalf("error resizing pty: %s", err)
			}

			sendPtyResize(w, h, ws)
		}
	}
}
