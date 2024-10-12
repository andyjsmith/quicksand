package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Manager struct {
	DB             *db.Queries
	DBPool         *pgxpool.Pool
	Config         map[string]interface{}
	CustomNetworks []db.Network
}

func NewManager(database *db.Queries, pool *pgxpool.Pool) *Manager {
	return &Manager{
		DB:             database,
		DBPool:         pool,
		Config:         make(map[string]interface{}),
		CustomNetworks: make([]db.Network, 0),
	}
}

// Load config from database
func (m *Manager) LoadConfig() error {
	// Load key-value config
	config, err := m.DB.ListConfig(context.Background())
	if err != nil {
		return err
	}

	configMap, err := parseConfig(config)
	if err != nil {
		return err
	}

	m.Config = configMap

	// Load custom networks
	networks, err := m.DB.GetNetworks(context.Background())
	if err != nil {
		return err
	}

	m.CustomNetworks = networks

	return nil
}

// Parse database config into a map of string to {nil, string, int, float, bool}
func parseConfig(d []db.Config) (map[string]interface{}, error) {
	slog.Debug("parsing config")
	config := make(map[string]interface{})

	for _, c := range d {
		slog.Debug("parsing config key: " + c.Key)
		if !c.Value.Valid {
			config[c.Key] = nil
			continue
		}

		switch c.Type {
		case db.ConfigTypeString:
			config[c.Key] = c.Value.String
		case db.ConfigTypeInteger:
			i, err := strconv.Atoi(c.Value.String)
			if err != nil {
				return nil, fmt.Errorf("could not parse key '%s' as integer: %v", c.Key, err)
			}
			config[c.Key] = i
		case db.ConfigTypeBoolean:
			b, err := strconv.ParseBool(c.Value.String)
			if err != nil {
				return nil, fmt.Errorf("could not parse key '%s' as boolean: %v", c.Key, err)
			}
			config[c.Key] = b
		case db.ConfigTypeFloat:
			f, err := strconv.ParseFloat(c.Value.String, 64)
			if err != nil {
				return nil, fmt.Errorf("could not parse key '%s' as float: %v", c.Key, err)
			}
			config[c.Key] = f
		default:
			slog.Error("Unknown config type: " + string(c.Type))
		}
	}

	return config, nil
}

func getValue[T int | string | bool | float64](m *Manager, key string) (T, error) {
	val, ok := m.Config[key]
	if !ok {
		return *new(T), errors.New("key not found: " + key)
	}

	if val == nil {
		return *new(T), errors.New("value is nil")
	}

	t, ok := val.(T)
	if !ok {
		return *new(T), errors.New("value does not match requested type")
	}
	return t, nil
}

func (m *Manager) GetInt(key string) (int, error) {
	return getValue[int](m, key)
}

func (m *Manager) GetString(key string) (string, error) {
	return getValue[string](m, key)
}

func (m *Manager) GetBool(key string) (bool, error) {
	return getValue[bool](m, key)
}

func (m *Manager) GetFloat(key string) (float64, error) {
	return getValue[float64](m, key)
}

func setValue(m *Manager, key string, value interface{}) {
	m.Config[key] = value
}

func (m *Manager) SetInt(key string, value int) {
	setValue(m, key, value)
}

func (m *Manager) SetString(key string, value string) {
	setValue(m, key, value)
}

func (m *Manager) SetBool(key string, value bool) {
	setValue(m, key, value)
}

func (m *Manager) SetFloat(key string, value float64) {
	setValue(m, key, value)
}

func (m *Manager) SaveConfig(q *db.Queries) error {
	// Begin transaction
	tx, err := m.DBPool.Begin(context.Background())
	if err != nil {
		return err
	}

	defer tx.Rollback(context.Background()) //nolint:errcheck
	qtx := q.WithTx(tx)

	// Parse and save each config option
	for k, v := range m.Config {
		value := pgtype.Text{String: "", Valid: true}
		if v == nil {
			value.Valid = false
		}

		// Convert to string
		switch t := v.(type) {
		case int:
			value.String = strconv.Itoa(t)
		case string:
			value.String = t
		case bool:
			value.String = strconv.FormatBool(t)
		case float64:
			value.String = strconv.FormatFloat(t, 'f', -1, 64)
		default:
			return errors.New("encountered unknown type for key '" + k + "' while saving config")
		}

		// Save to DB
		err := qtx.UpdateConfig(context.Background(), db.UpdateConfigParams{
			Key:   k,
			Value: value,
			Type:  db.ConfigTypeString,
		})
		if err != nil {
			return err
		}
	}

	return tx.Commit(context.Background())
}

func (m *Manager) GetCustomNetwork(id string) (*db.Network, error) {
	for _, network := range m.CustomNetworks {
		if network.ID.String() == id {
			return &network, nil
		}
	}

	return nil, errors.New("custom network not found")
}
