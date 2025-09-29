package config

import "tesseract/common"

type ClientConfigOperations struct{}

// func NewClientConfigOperations(keyOps common.KeyOperations) *ClientConfigOperations {
// 	return &ClientConfigOperations{
// 		keyOps: keyOps,
// 	}
// }

func (cco *ClientConfigOperations) Validate(config *common.ClientConfig) error {
	// Add validation logic if needed
	return nil
}

func (cco *ClientConfigOperations) NewDefaultConfig() *common.ClientConfig {
	return &common.ClientConfig{
		Endpoints: []common.ClientEndpoint{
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
