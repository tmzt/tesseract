package config

type ClientConfig struct {
	ServerEndpoint string  `json:"server_endpoint," yaml:"server_endpoint"`
	LocalPort      int     `json:"local_port," yaml:"local_port"`
	ConnectToken   string  `json:"connect_token," yaml:"connect_token"`
	SignedToken    *string `json:"signed_token," yaml:"signed_token"`
	AutoReconnect  bool    `json:"auto_reconnect," yaml:"auto_reconnect"`
	RetryInterval  int     `json:"retry_interval," yaml:"retry_interval"` // seconds
}
