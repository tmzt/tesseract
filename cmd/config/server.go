package config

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
