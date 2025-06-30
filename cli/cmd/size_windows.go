//go:build windows

package main

import (
	"log"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/term"
)

func registerSizeChangeHandler(_ chan os.Signal) {}

func getTermSize() (int, int, error) {
	return term.GetSize(int(os.Stdout.Fd()))
}

// createPtyResizeFunc creates a function that stores the last term size and resizes if changed
func createPtyResizeFunc(ws *websocket.Conn, _ chan os.Signal) func() {
	lastW, lastH, err := getTermSize()
	if err != nil {
		log.Fatalf("error resizing pty: %s", err)
	}

	sendPtyResize(lastW, lastH, ws)

	return func() {
		for {
			w, h, err := getTermSize()
			if err != nil {
				log.Fatalf("error resizing pty: %s", err)
			}

			if w != lastW || h != lastH {
				// Only send if different from the last size
				lastW, lastH = w, h
				sendPtyResize(w, h, ws)
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
}
