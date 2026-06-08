package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFilename = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
	CurrentUserId   string `json:"current_user_id"`
}

func Read() (Config, error) {
	config := Config{}
	configPath, err := getConfigFilePath()
	if err != nil {
		return config, err
	}
	jdata, err := os.ReadFile(configPath)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal(jdata, &config)
	if err != nil {
		return config, err
	}
	return config, nil
}

func (c Config) SetUser(username string, uuid string) error {
	c.CurrentUserName = username
	c.CurrentUserId = uuid
	err := c.writeConfig()
	if err != nil {
		return err
	}
	return nil
}

func (c Config) writeConfig() error {
	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	jdata, err := json.Marshal(&c)
	if err != nil {
		return err
	}
	err = os.WriteFile(configPath, []byte(jdata), 0)
	if err != nil {
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, configFilename), nil
}
