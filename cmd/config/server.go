package config

import "fmt"

type HttpServerEndpoint struct {
	Prefix *string `json:"prefix," yaml:"prefix"`
	URL    *string `json:"url," yaml:"url"`
}

type TcpServerEndpoint struct {
	Host         string  `json:"host," yaml:"host"`
	Port         int     `json:"port," yaml:"port"`
	ConnectToken *string `json:"connect_token," yaml:"connect_token"`
	ECPublicKey  *string `json:"ec_public_key," yaml:"ec_public_key"`
}

type ServerConfig struct {
	HttpEndpoints []HttpServerEndpoint `json:"http_endpoints," yaml:"http_endpoints"`
	TcpEndpoints  []TcpServerEndpoint  `json:"tcp_endpoints," yaml:"tcp_endpoints"`
}

type ServerConfigOperations struct{}

func (s *ServerConfigOperations) Validate(config *ServerConfig) error {
	if len(config.HttpEndpoints) == 0 && len(config.TcpEndpoints) == 0 {
		return fmt.Errorf("no endpoints defined")
	}

	// Validate HTTP endpoints
	for i, endpoint := range config.HttpEndpoints {
		if endpoint.Prefix == nil {
			return fmt.Errorf("HTTP endpoint %d missing prefix", i)
		}
		if endpoint.URL == nil {
			return fmt.Errorf("HTTP endpoint %d missing URL", i)
		}
	}

	// Validate TCP endpoints
	for i, endpoint := range config.TcpEndpoints {
		if endpoint.Host == "" {
			return fmt.Errorf("TCP endpoint %d missing host", i)
		}
		if endpoint.Port <= 0 || endpoint.Port > 65535 {
			return fmt.Errorf("TCP endpoint %d has invalid port %d", i, endpoint.Port)
		}
		if endpoint.ConnectToken == nil {
			return fmt.Errorf("TCP endpoint %d missing connect_token", i)
		}
	}

	return nil
}

func (s *ServerConfigOperations) NewDefaultConfig() *ServerConfig {
	return &ServerConfig{
		HttpEndpoints: []HttpServerEndpoint{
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
		TcpEndpoints: []TcpServerEndpoint{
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
}
