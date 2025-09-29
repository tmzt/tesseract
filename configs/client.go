package configs

import "strings"

type ClientEndpoint struct {
	ConnectToken  string `json:"connect_token," yaml:"connect_token"`
	AutoReconnect bool   `json:"auto_reconnect," yaml:"auto_reconnect"`
	LocalPort     int    `json:"local_port," yaml:"local_port"`
}

type ClientConfig struct {
	Endpoints        []ClientEndpoint `json:"endpoints," yaml:"endpoints"`
	ServerEndpoint   string           `json:"server_endpoint," yaml:"server_endpoint"`
	AutoReconnectAll bool             `json:"auto_reconnect_all," yaml:"auto_reconnect_all"`
	RetryInterval    int              `json:"retry_interval," yaml:"retry_interval"` // seconds
}

func (c *ClientConfig) GetConnectionConfig(connectToken string) *ClientEndpoint {
	for _, endpoint := range c.Endpoints {
		if strings.EqualFold(endpoint.ConnectToken, connectToken) {
			return &endpoint
		}
	}
	return nil
}
