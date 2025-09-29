package main

import (
	"io/ioutil"
	"log"
	"net/url"
	"os"

	"gopkg.in/yaml.v3"
)

type HttpEndpoint struct {
	Prefix *string ` json:"prefix," yaml:"prefix"`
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

func (c *Config) toProxyMap() *ProxyMap {
	proxyMap := &ProxyMap{
		Http: make(map[string]*url.URL),
		Tcp:  make(map[string]TcpEndpoint),
	}

	// Populate HTTP endpoints
	for _, httpEndpoint := range c.HttpEndpoints {
		if httpEndpoint.Prefix != nil && httpEndpoint.URL != nil {
			parsed, err := url.Parse(*httpEndpoint.URL)
			if err != nil {
				log.Printf("Invalid URL in config for prefix %s: %v", *httpEndpoint.Prefix, err)
				continue
			}
			proxyMap.Http[*httpEndpoint.Prefix] = parsed
		}
	}

	// Populate TCP endpoints
	for _, tcpEndpoint := range c.TcpEndpoints {
		if tcpEndpoint.ConnectToken != nil {
			proxyMap.Tcp[*tcpEndpoint.ConnectToken] = tcpEndpoint
		}
	}

	return proxyMap
}

type ProxyMap struct {
	Http map[string]*url.URL
	Tcp  map[string]TcpEndpoint
}

var config *Config
var proxyMap *ProxyMap

func strPtr(s string) *string {
	return &s
}

func mustParseURL(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		log.Fatalf("Failed to parse URL %s: %v", s, err)
	}
	return u
}

func loadServerConfig() {
	// Try to load from config file first, fall back to example configuration
	config, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	setGlobalConfig(config)

	// // Example configuration (fallback)
	// config = &Config{
	// 	HttpEndpoints: []HttpEndpoint{
	// 		{
	// 			Prefix: strPtr("/service1"),
	// 			URL:    mustParseURL("http://localhost:8081"),
	// 		},
	// 		{
	// 			Prefix: strPtr("/service2"),
	// 			URL:    mustParseURL("http://localhost:8082"),
	// 		},
	// 	},
	// 	TcpEndpoints: []TcpEndpoint{
	// 		{
	// 			Host:         "localhost",
	// 			Port:         22,
	// 			ConnectToken: strPtr("ssh-token"),
	// 		},
	// 		{
	// 			Host:         "localhost",
	// 			Port:         6443,
	// 			ConnectToken: strPtr("k8s-token"),
	// 		},
	// 	},
	// }

	proxyMap = config.toProxyMap()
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

	return ioutil.WriteFile(filename, data, 0644)
}

// setGlobalConfig sets the global config and proxyMap variables
func setGlobalConfig(c *Config) {
	config = c
	proxyMap = config.toProxyMap()
}

// configExists checks if a config file exists
func configExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// configCommand handles config-related subcommands
func configCommand(action, filename string) {
	switch action {
	case "generate":
		generateExampleConfig(filename)
	case "validate":
		validateConfig(filename)
	default:
		log.Fatalf("Unknown config action: %s. Use 'generate' or 'validate'", action)
	}
}

// generateExampleConfig creates an example configuration file
func generateExampleConfig(filename string) {
	if configExists(filename) {
		log.Fatalf("Config file %s already exists. Remove it first if you want to regenerate.", filename)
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
		log.Fatalf("Failed to save example config: %v", err)
	}

	log.Printf("Example configuration saved to %s", filename)
}

// validateConfig validates a configuration file
func validateConfig(filename string) {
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
}
