package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

const configSchema = "config.schema.json"

var (
	configuration     *Config
	configurationLock sync.RWMutex
)

type CustomNetwork struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Bridge  string `json:"bridge"`
	Enabled bool   `json:"enabled"`
}

type Config struct {
	Networks struct {
		Management struct {
			Bridge string `json:"bridge"`
			IP     string `json:"ip"`
		} `json:"management"`
		Isolated struct {
			Enabled bool `json:"enabled"`
		} `json:"isolated"`
		Internet struct {
			Enabled bool   `json:"enabled"`
			Bridge  string `json:"bridge"`
		} `json:"internet"`
		CFWarp struct {
			Enabled bool   `json:"enabled"`
			Token   string `json:"token"`
		} `json:"cfwarp"`
		Custom []CustomNetwork `json:"custom"`
	} `json:"networks"`
	Deployments struct {
		Cleanup struct {
			SuspendAfter uint `json:"suspendAfter"`
			DestroyAfter uint `json:"destroyAfter"`
		} `json:"cleanup"`
	} `json:"deployments"`
}

type ConfigWithSchema struct {
	Schema string `json:"$schema"`

	Config
}

func Get() *Config {
	configurationLock.RLock()
	defer configurationLock.RUnlock()

	if configuration == nil {
		panic("Configuration is not loaded")
	}

	return configuration
}

func Update(setter func(*Config)) {
	if configuration == nil {
		panic("Configuration is not loaded")
	}
	configurationLock.Lock()
	defer configurationLock.Unlock()
	setter(configuration)
}

func Set(config *Config) {
	configurationLock.Lock()
	defer configurationLock.Unlock()
	configuration = config
}

func Load(filename string) error {
	rawConfig, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	if len(rawConfig) == 0 {
		return fmt.Errorf("config file is empty")
	}

	config := &Config{}
	if err = json.Unmarshal(rawConfig, config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	configurationLock.Lock()
	configuration = config
	configurationLock.Unlock()

	return nil
}

func Save(filename string) error {
	configurationLock.RLock()
	defer configurationLock.RUnlock()
	configWithSchema := ConfigWithSchema{
		Schema: configSchema,
		Config: *configuration,
	}
	rawConfig, err := json.MarshalIndent(configWithSchema, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}
	return os.WriteFile(filename, rawConfig, 0o644)
}

func GetCustomNetwork(id string) (CustomNetwork, error) {
	for _, network := range Get().Networks.Custom {
		if network.ID == id {
			return network, nil
		}
	}
	return CustomNetwork{}, errors.New("custom network not found")
}
