package app

import (
	"github.com/andyjsmith/quicksand/internal/config"
	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/andyjsmith/quicksand/internal/events"
	"github.com/andyjsmith/quicksand/internal/proxmox"
	"github.com/andyjsmith/quicksand/internal/tasks"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	ListenAddr    string
	ProxmoxAPI    string
	ProxmoxNode   string
	TokenID       string
	Secret        string
	GuacdAddr     string
	PostgresUri   string
	DBPool        *pgxpool.Pool
	DB            *db.Queries
	ProxClient    *proxmox.Client
	EventManager  *events.EventManager
	TaskManager   *tasks.Manager
	ConfigManager *config.Manager
}
