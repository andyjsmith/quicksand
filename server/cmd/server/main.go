package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/andyjsmith/quicksand/api/router"
	"github.com/andyjsmith/quicksand/internal/config"
	"github.com/andyjsmith/quicksand/internal/proxmox"
)

func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	appConf := config.AppConfig{
		ListenAddr:  getEnv("LISTEN", ""),
		ProxmoxAPI:  getEnv("PROXMOX_API", ""),
		ProxmoxNode: getEnv("PROXMOX_NODE", ""),
		TokenID:     getEnv("PROXMOX_TOKEN_ID", ""),
		Secret:      getEnv("PROXMOX_SECRET", ""),
		GuacdAddr:   getEnv("GUACD_ADDR", ""),
	}

	_, err := proxmox.New(proxmox.ClientOptions{
		APIAddr:    appConf.ProxmoxAPI,
		APITokenID: appConf.TokenID,
		APISecret:  appConf.Secret,
		IgnoreTLS:  true,
		Node:       appConf.ProxmoxNode,
	})

	if err != nil {
		slog.Error("Failed to connect to proxmox: " + err.Error())
		return
	}

	r := router.New(&appConf)

	s := &http.Server{
		Addr:           appConf.ListenAddr,
		Handler:        r,
		MaxHeaderBytes: 1 << 20,
	}

	slog.Info("Listening on " + appConf.ListenAddr)
	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
