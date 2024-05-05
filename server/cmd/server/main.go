package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/andyjsmith/quicksand/api/router"
	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getEnv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	fmt.Println("Missing environment variable: " + key)
	os.Exit(1)
	return ""
}

func getEnvDefault(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	appConf := &config.AppConfig{
		ListenAddr:  getEnv("LISTEN"),
		ProxmoxAPI:  getEnv("PROXMOX_API"),
		ProxmoxNode: getEnv("PROXMOX_NODE"),
		TokenID:     getEnv("PROXMOX_TOKEN_ID"),
		Secret:      getEnv("PROXMOX_SECRET"),
		GuacdAddr:   getEnv("GUACD_ADDR"),
		PostgresUri: getEnv("POSTGRES_URI"),
	}

	proxClient, err := proxmox.New(proxmox.ClientOptions{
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

	appConf.ProxClient = proxClient

	// Connect to DB
	pool, err := pgxpool.New(context.Background(), appConf.PostgresUri)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	appConf.DBPool = pool
	appConf.DB = db.New(appConf.DBPool)

	// Test DB connection
	err = pool.Ping(context.Background())
	if err != nil {
		panic(err)
	}

	r := router.New(appConf)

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
