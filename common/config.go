package common

import (
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

// LoadConfig loads configuration from a YAML file
func LoadConfig[T any](filename string) (*T, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config T
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveConfig saves configuration to a YAML file
func SaveConfig[T any](filename string, config *T) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// ConfigExists checks if a config file exists
func ConfigExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// EnsureConfigDir ensures the directory for the config file exists
func EnsureConfigDir(dir string) {
	// dir := os.DirFS(filename)

	st, err := os.Stat(dir)
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Failed to access config directory %s: %v", dir, err)
	}

	if err == nil && !st.IsDir() {
		log.Fatalf("Config path %s exists and is not a directory", dir)
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Failed to create config directory %s: %v", dir, err)
	}
}
