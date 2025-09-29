package config

import "tesseract/configs"

type ClientConfigOperations struct{}

// func NewClientConfigOperations(keyOps common.KeyOperations) *ClientConfigOperations {
// 	return &ClientConfigOperations{
// 		keyOps: keyOps,
// 	}
// }

func (cco *ClientConfigOperations) Validate(config *configs.ClientConfig) error {
	// Add validation logic if needed
	return nil
}

func (cco *ClientConfigOperations) NewDefaultConfig() *configs.ClientConfig {
	return &configs.ClientConfig{
		Endpoints: []configs.ClientEndpoint{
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
