package config

import (
	"encoding/json"
	"log"
	"os"
)

const myConfigPath = "/.gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() Config {
	cfgPath := getConfigPath()

	fileBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Fatalf("error reading: %v", err)
	}

	var cfg Config
	err = json.Unmarshal(fileBytes, &cfg)
	if err != nil {
		log.Fatalf("error unmarshalling: %v", err)
	}

	return cfg
}

func (cfg Config) SetUser(user string) error {
	cfgPath := getConfigPath()
	cfg.CurrentUserName = user

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	err = os.WriteFile(cfgPath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("could not load homedir")
	}

	return homeDir + myConfigPath
}
