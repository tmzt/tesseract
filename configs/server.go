package configs

import (
	"fmt"
	"net/url"
	"strings"
	"tesseract/common"
)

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

type ProxyMap struct {
	Http map[string]*url.URL
	Tcp  map[string]TcpServerEndpoint
}

func (c *ServerConfig) ProxyMap() *ProxyMap {
	proxyMap := &ProxyMap{
		Http: make(map[string]*url.URL),
		Tcp:  make(map[string]TcpServerEndpoint),
	}

	for _, endpoint := range c.HttpEndpoints {
		if endpoint.Prefix != nil && endpoint.URL != nil {
			proxyMap.Http[*endpoint.Prefix] = common.MustParseURL(*endpoint.URL)
		}
	}

	for _, endpoint := range c.TcpEndpoints {
		proxyMap.Tcp[endpoint.Host] = endpoint
	}

	return proxyMap
}

func (c *ServerConfig) Summarize() string {
	var sb strings.Builder
	sb.WriteString("Server Configuration Summary:\n")
	sb.WriteString("HTTP Endpoints:\n")
	for i, endpoint := range c.HttpEndpoints {
		sb.WriteString(fmt.Sprintf("  %d. Prefix: %v, URL: %v\n", i+1, endpoint.Prefix, endpoint.URL))
	}
	sb.WriteString("TCP Endpoints:\n")
	for i, endpoint := range c.TcpEndpoints {
		sb.WriteString(fmt.Sprintf("  %d. Host: %s, Port: %d, Connect Token: %v\n", i+1, endpoint.Host, endpoint.Port, endpoint.ConnectToken))
	}
	return sb.String()
}
