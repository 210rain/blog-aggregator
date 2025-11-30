package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	homedir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error getting home dir: %v", err)
	}

	return fmt.Sprintf("%s/%s", homedir, configFileName), nil
}

func Read() (*Config, error) {

	config := Config{}
	fullpath, _ := getConfigFilePath()

	data, err := os.ReadFile(fullpath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file")
	}
	//fmt.Printf("%s\n", string(data))
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed unmarshaling data: %v", err)
	}
	return &config, nil
}

func (c *Config) SetUser(user string) error {
	c.CurrentUserName = user

	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("error marshaling config to json: %v", err)
	}

	path, err := getConfigFilePath()

	if err != nil {
		return fmt.Errorf("error retrieving config file path: %v", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("error opening file at path %s: %v", path, err)
	}
	defer f.Close()
	_, err = f.Write(data)
	if err != nil {
		return fmt.Errorf("error writing data: %v", err)
	}
	return nil
}
