package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name:`
}

func Read() (Config, error) {
	home, err := os.UserHomeDir()
	path := filepath.Join(home, configFileName)
	bytes, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer bytes.Close()

	decoder := json.NewDecoder(bytes)
	data := Config{}
	valErr := decoder.Decode(&data)
	if valErr != nil {
		return Config{}, valErr
	}
	return data, nil
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, configFileName)

	jsonData, err := os.Create(path)
	if err != nil {
		return err
	}
	defer jsonData.Close()

	encoder := json.NewEncoder(jsonData)
	writeErr := encoder.Encode(c)
	if writeErr != nil {
		return writeErr
	}
	return nil
}
