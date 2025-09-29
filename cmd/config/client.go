package config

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

type ClientConfigOperations struct{}

func (cco *ClientConfigOperations) Validate(config *ClientConfig) error {
	// Add validation logic if needed
	return nil
}

func (cco *ClientConfigOperations) NewDefaultConfig() *ClientConfig {
	return &ClientConfig{
		Endpoints: []ClientEndpoint{
			{
				ConnectToken:  "ssh-production",
				AutoReconnect: true,
				LocalPort:     2222,
			},
			{
				ConnectToken:  "k8s-production",
				AutoReconnect: true,
				LocalPort:     9443,
			},
		},
		ServerEndpoint:   "localhost:9090",
		AutoReconnectAll: true,
		RetryInterval:    5,
	}
}
