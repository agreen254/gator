package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const CFG_PATH_FROM_HOME = "/.config/gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return home + CFG_PATH_FROM_HOME, nil
}

func Read() (Config, error) {
	var config Config

	path, err := getConfigPath()
	if err != nil {
		return config, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("failed to read file: %w", err)
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		return config, errors.New("invalid config format")
	}

	return config, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUsername = username
	err := write(*c)
	if err != nil {
		return err
	}
	return nil
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	path, err := getConfigPath()
	if err != nil {
		return err
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return err
	}
	return nil
}
