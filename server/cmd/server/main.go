package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"

	"github.com/andyjsmith/quicksand/api/router"
	"github.com/andyjsmith/quicksand/internal/app"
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

	logfile, err := os.OpenFile("quicksand.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}
	writer := io.MultiWriter(os.Stdout, logfile)
	jsonHandler := slog.NewJSONHandler(writer, nil)
	logger := slog.New(jsonHandler)
	slog.SetDefault(logger)

	err = config.Load("config.json")
	if err != nil {
		slog.Error("Failed to load config: " + err.Error())
		return
	}
	err = config.Save("config.json")
	if err != nil {
		slog.Error("Failed to save config: " + err.Error())
		return
	}

	config.Update(func(c *config.Config) {
		c.Deployments.Cleanup.SuspendAfter = 10
	})

	server := &app.Server{
		Environment: app.Environment(getEnvDefault("ENVIRONMENT", string(app.Production))),
		ListenAddr:  getEnv("LISTEN"),
		ProxmoxAPI:  getEnv("PROXMOX_API"),
		ProxmoxNode: getEnv("PROXMOX_NODE"),
		TokenID:     getEnv("PROXMOX_TOKEN_ID"),
		Secret:      getEnv("PROXMOX_SECRET"),
		GuacdAddr:   getEnv("GUACD_ADDR"),
		PostgresUri: getEnv("POSTGRES_URI"),
	}

	proxClient, err := proxmox.New(proxmox.ClientOptions{
		APIAddr:    server.ProxmoxAPI,
		APITokenID: server.TokenID,
		APISecret:  server.Secret,
		IgnoreTLS:  true,
		Node:       server.ProxmoxNode,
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

	server.ProxClient = proxClient

	// Connect to DB
	pool, err := pgxpool.New(context.Background(), server.PostgresUri)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	server.DBPool = pool
	server.DB = db.New(server.DBPool)

	// Test DB connection
	err = pool.Ping(context.Background())
	if err != nil {
		panic(err)
	}
	slog.Debug("Connected to DB")

	// TODO: Use tern to do actual migrations
	// Check if we have tables
	const numTablesQuery = "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE';"
	var numTables int
	err = pool.QueryRow(context.Background(), numTablesQuery).Scan(&numTables)
	if err != nil {
		slog.Error("Failed to get number of tables: " + err.Error())
		return
	}

	if numTables == 0 {
		// Create tables
		dbSchema, err := os.ReadFile("server/internal/db/schema.sql")
		if err != nil {
			slog.Error("Failed to read db schema: " + err.Error())
			return
		}
		_, err = pool.Exec(context.Background(), string(dbSchema))
		if err != nil {
			slog.Error("Failed to create DB: " + err.Error())
			return
		}
	}

	// Start event manager
	server.EventManager = events.NewManager(server.DB)

	r := router.New(server)

	s := &http.Server{
		Addr:           server.ListenAddr,
		Handler:        r,
		MaxHeaderBytes: 1 << 20,
	}

	// Starting scheduler
	slog.Debug("Starting scheduler")
	server.TaskManager = tasks.NewManager(server.DB, server.ProxClient)
	server.TaskManager.Scheduler.Start()

	slog.Info("Listening on " + server.ListenAddr)
	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
