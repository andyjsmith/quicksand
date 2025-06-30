package gui

import (
	"log/slog"

	"github.com/gen2brain/beeep"
)

func Notify(title string, message string) {
	err := beeep.Notify(title, message, "")
	if err != nil {
		slog.Error(err.Error())
	}
}
