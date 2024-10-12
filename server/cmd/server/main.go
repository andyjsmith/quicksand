package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/andyjsmith/quicksand/api/router"
	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/andyjsmith/quicksand/internal/tasks"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

// getEnv gets a requested environment variable or kills the program
func getEnv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	slog.Error("Missing environment variable: " + key)
	os.Exit(1)
	return ""
}

// getEnvDefault gets a requested environment variable or uses a fallback if not set
func getEnvDefault(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func main() {
	var logLevel slog.Level
	requestedLogLevel := getEnvDefault("LOG_LEVEL", "INFO")
	err := logLevel.UnmarshalText([]byte(requestedLogLevel))
	if err != nil {
		slog.Error("Failed to parse log level: " + err.Error() + ", using default of INFO")
		logLevel = slog.LevelInfo
	}
	slog.SetLogLoggerLevel(logLevel)
	logrus.SetLevel(logrus.TraceLevel)

	app := &config.AppConfig{
		ListenAddr:  getEnv("LISTEN"),
		ProxmoxAPI:  getEnv("PROXMOX_API"),
		ProxmoxNode: getEnv("PROXMOX_NODE"),
		TokenID:     getEnv("PROXMOX_TOKEN_ID"),
		Secret:      getEnv("PROXMOX_SECRET"),
		GuacdAddr:   getEnv("GUACD_ADDR"),
		PostgresUri: getEnv("POSTGRES_URI"),
	}

	proxClient, err := proxmox.New(proxmox.ClientOptions{
		APIAddr:    app.ProxmoxAPI,
		APITokenID: app.TokenID,
		APISecret:  app.Secret,
		IgnoreTLS:  true,
		Node:       app.ProxmoxNode,
	})

	if err != nil {
		slog.Error("Failed to connect to proxmox: " + err.Error())
		return
	}

	proxmoxTasks, err := proxClient.Tasks(1000)
	if err != nil {
		slog.Error("Failed to get tasks: " + err.Error())
		return
	}
	slog.Debug("TASKS:")
	for _, task := range proxmoxTasks {
		slog.Debug("\t", "status", task.Status, "UPID", task.UPID, "Type", slog.StringValue(task.Type))
	}

	app.ProxClient = proxClient

	// Connect to DB
	pool, err := pgxpool.New(context.Background(), app.PostgresUri)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	app.DBPool = pool
	app.DB = db.New(app.DBPool)

	// Test DB connection
	err = pool.Ping(context.Background())
	if err != nil {
		panic(err)
	}
	slog.Debug("Connected to DB")

	// Start event manager
	app.EventManager = events.NewManager(app.DB)

	// Load config
	err = app.LoadConfig()
	if err != nil {
		slog.Error("Failed to load config: " + err.Error())
		os.Exit(1)
	}
	slog.Debug("Loaded config")

	r := router.New(app)

	s := &http.Server{
		Addr:           app.ListenAddr,
		Handler:        r,
		MaxHeaderBytes: 1 << 20,
	}

	// Starting scheduler
	slog.Debug("Starting scheduler")
	app.TaskManager = tasks.NewManager(app.DB, app.ProxClient)
	app.TaskManager.Scheduler.Start()

	slog.Info("Listening on " + app.ListenAddr)
	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
