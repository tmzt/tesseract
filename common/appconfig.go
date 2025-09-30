package common

import (
	"log"
	"os"
)

const (
	ServerConfigPath  = ".tesseract/server.yaml"
	ClientConfigPath  = ".tesseract/client.yaml"
	SecretsConfigPath = ".tesseract/secrets.yaml"
)

type AppConfig struct {
	Server  *ServerConfig  `yaml:"server"`
	Client  *ClientConfig  `yaml:"client"`
	Secrets *SecretsConfig `yaml:"secrets"`
}

func LoadAppConfig() *AppConfig {
	res := &AppConfig{}

	if !FileExists(SecretsConfigPath) {
		log.Fatalf("Secrets config not found at %s. Please run '%s config gen secrets' to create default secrets (private key) file.", os.Args[0], SecretsConfigPath)
	}

	secrets, err := LoadConfig[SecretsConfig](SecretsConfigPath)
	if err != nil {
		log.Fatalf("Failed to load secrets config from %s: %v", SecretsConfigPath, err)
	}

	res.Secrets = secrets

	// Load server and client if exists
	if FileExists(ServerConfigPath) {
		serverConfig, err := LoadConfig[ServerConfig](ServerConfigPath)
		if err != nil {
			log.Fatalf("Failed to load server config from %s: %v", ServerConfigPath, err)
		}
		res.Server = serverConfig
	}

	if FileExists(ClientConfigPath) {
		clientConfig, err := LoadConfig[ClientConfig](ClientConfigPath)
		if err != nil {
			log.Fatalf("Failed to load client config from %s: %v", ClientConfigPath, err)
		}
		res.Client = clientConfig
	}

	return res
}
