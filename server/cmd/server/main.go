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
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/andyjsmith/quicksand/internal/scheduler"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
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
	logrus.SetLevel(logrus.TraceLevel)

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

	tasks, err := proxClient.Tasks(1000)
	if err != nil {
		slog.Error("Failed to get tasks: " + err.Error())
		return
	}
	slog.Info("TASKS:")
	for _, task := range tasks {
		slog.Info("\t", "status", task.Status, "UPID", task.UPID, "Type", slog.StringValue(task.Type))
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

	// Start event manager
	appConf.EventManager = events.NewManager(appConf.DB)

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

	// Starting scheduler
	slog.Info("Starting scheduler")
	sched := scheduler.New(appConf)
	sched.Start()

	slog.Info("Listening on " + appConf.ListenAddr)
	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
