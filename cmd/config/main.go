package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type HttpEndpoint struct {
	Prefix *string `json:"prefix," yaml:"prefix"`
	URL    *string `json:"url," yaml:"url"`
}

type TcpEndpoint struct {
	Host         string  `json:"host," yaml:"host"`
	Port         int     `json:"port," yaml:"port"`
	ConnectToken *string `json:"connect_token," yaml:"connect_token"`
	ECPublicKey  *string `json:"ec_public_key," yaml:"ec_public_key"`
}

type Config struct {
	HttpEndpoints []HttpEndpoint `json:"http_endpoints," yaml:"http_endpoints"`
	TcpEndpoints  []TcpEndpoint  `json:"tcp_endpoints," yaml:"tcp_endpoints"`
}

func strPtr(s string) *string {
	return &s
}

// loadConfig loads configuration from a YAML file
func loadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// saveConfig saves configuration to a YAML file
func saveConfig(filename string, config *Config) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// configExists checks if a config file exists
func configExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// Main entry point for the config command
func Main(args []string) error {
	if len(args) < 1 {
		log.Fatalf("config command requires an action: generate or validate")
	}

	action := args[0]
	filename := ".tesseract/server.yaml"
	if len(args) > 1 {
		filename = args[1]
	}

	switch action {
	case "generate":
		return generateExampleConfig(filename)
	case "validate":
		return validateConfig(filename)
	default:
		log.Fatalf("Unknown config action: %s. Use 'generate' or 'validate'", action)
	}

	return nil
}

// generateExampleConfig creates an example configuration file
func generateExampleConfig(filename string) error {
	if configExists(filename) {
		log.Fatalf("Config file %s already exists. Remove it first if you want to regenerate.", filename)
	}

	// Ensure directory exists
	dir := filename[:len(filename)-len("/server.yaml")]
	if dir == ".tesseract" {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return err
		}
	}

	exampleConfig := &Config{
		HttpEndpoints: []HttpEndpoint{
			{
				Prefix: strPtr("/api/v1"),
				URL:    strPtr("http://localhost:8081"),
			},
			{
				Prefix: strPtr("/api/v2"),
				URL:    strPtr("http://localhost:8082"),
			},
			{
				Prefix: strPtr("/web"),
				URL:    strPtr("http://localhost:3000"),
			},
		},
		TcpEndpoints: []TcpEndpoint{
			{
				Host:         "localhost",
				Port:         22,
				ConnectToken: strPtr("ssh-production"),
			},
			{
				Host:         "localhost",
				Port:         6443,
				ConnectToken: strPtr("k8s-cluster"),
			},
			{
				Host:         "database.internal",
				Port:         5432,
				ConnectToken: strPtr("postgres-db"),
				ECPublicKey:  strPtr("example-key"),
			},
		},
	}

	err := saveConfig(filename, exampleConfig)
	if err != nil {
		return err
	}

	log.Printf("Example configuration saved to %s", filename)
	return nil
}

// validateConfig validates a configuration file
func validateConfig(filename string) error {
	if !configExists(filename) {
		log.Fatalf("Config file %s does not exist", filename)
	}

	config, err := loadConfig(filename)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Basic validation
	if len(config.HttpEndpoints) == 0 && len(config.TcpEndpoints) == 0 {
		log.Fatalf("Config validation failed: no endpoints defined")
	}

	// Validate HTTP endpoints
	for i, endpoint := range config.HttpEndpoints {
		if endpoint.Prefix == nil {
			log.Fatalf("Config validation failed: HTTP endpoint %d missing prefix", i)
		}
		if endpoint.URL == nil {
			log.Fatalf("Config validation failed: HTTP endpoint %d missing URL", i)
		}
	}

	// Validate TCP endpoints
	for i, endpoint := range config.TcpEndpoints {
		if endpoint.Host == "" {
			log.Fatalf("Config validation failed: TCP endpoint %d missing host", i)
		}
		if endpoint.Port <= 0 || endpoint.Port > 65535 {
			log.Fatalf("Config validation failed: TCP endpoint %d has invalid port %d", i, endpoint.Port)
		}
		if endpoint.ConnectToken == nil {
			log.Fatalf("Config validation failed: TCP endpoint %d missing connect_token", i)
		}
	}

	log.Printf("Config file %s is valid", filename)
	log.Printf("  HTTP endpoints: %d", len(config.HttpEndpoints))
	log.Printf("  TCP endpoints: %d", len(config.TcpEndpoints))

	return nil
}
