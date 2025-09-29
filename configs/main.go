package configs

import (
	"log"
	"os"
	"tesseract/common"
)

const (
	ServerConfigPath   = ".tesseract/server.yaml"
	ClientConfigPath   = ".tesseract/client.yaml"
	SecurityConfigPath = ".tesseract/security.yaml"
)

type AppConfig struct {
	Server   *ServerConfig   `yaml:"server"`
	Client   *ClientConfig   `yaml:"client"`
	Security *SecurityConfig `yaml:"security"`
}

func LoadAppConfig() *AppConfig {
	res := &AppConfig{}

	if !common.FileExists(SecurityConfigPath) {
		log.Fatalf("Security config not found at %s. Please run '%s config gen security' to create default security (private key) file.", os.Args[0], SecurityConfigPath)
	}

	securityConfig, err := common.LoadConfig[SecurityConfig](SecurityConfigPath)
	if err != nil {
		log.Fatalf("Failed to load security config from %s: %v", SecurityConfigPath, err)
	}

	res.Security = securityConfig

	// Load server and client if exists
	if common.FileExists(ServerConfigPath) {
		serverConfig, err := common.LoadConfig[ServerConfig](ServerConfigPath)
		if err != nil {
			log.Fatalf("Failed to load server config from %s: %v", ServerConfigPath, err)
		}
		res.Server = serverConfig
	}

	if common.FileExists(ClientConfigPath) {
		clientConfig, err := common.LoadConfig[ClientConfig](ClientConfigPath)
		if err != nil {
			log.Fatalf("Failed to load client config from %s: %v", ClientConfigPath, err)
		}
		res.Client = clientConfig
	}

	return res
}
