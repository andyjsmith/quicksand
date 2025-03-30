package app

import (
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/andyjsmith/quicksand/internal/tasks"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Environment string

const (
	Production  Environment = "production"
	Development Environment = "development"
)

type Server struct {
	Environment  Environment
	ListenAddr   string
	ProxmoxAPI   string
	ProxmoxNode  string
	TokenID      string
	Secret       string
	GuacdAddr    string
	PostgresUri  string
	DBPool       *pgxpool.Pool
	DB           *db.Queries
	ProxClient   *proxmox.Client
	EventManager *events.EventManager
	TaskManager  *tasks.Manager
}
