package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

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

func loadServerConfig(configPath string) {
	var err error
	config, err = loadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config from %s: %v", configPath, err)
	}

	proxyMap = config.toProxyMap()
}

func handleConnect(w http.ResponseWriter, r *http.Request) {
	// Use the hostname as the "ConnectToken" and expect the signed token as the path
	connectToken := r.Host
	signedToken := r.URL.Path[1:] // Remove leading '/'

	log.Printf("CONNECT request for %s with token %s", connectToken, signedToken)

	tcpEndpoint, exists := proxyMap.Tcp[connectToken]
	if !exists {
		log.Printf("No TCP endpoint found for token: %s", connectToken)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	addr := net.JoinHostPort(tcpEndpoint.Host, fmt.Sprintf("%d", tcpEndpoint.Port))

	log.Printf("Establishing tunnel to %s", addr)

	// Extract target host and port from CONNECT request
	destConn, err := net.Dial("tcp", addr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)

	// Hijack the client connection to tunnel data
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}
	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()
	defer destConn.Close()

	// Tunnel data between client and destination
	go io.Copy(destConn, clientConn)
	io.Copy(clientConn, destConn)
}

func handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Find the matching service based on path prefix
	var targetURL *url.URL
	var matchedPrefix string

	for prefix, serviceURL := range proxyMap.Http {
		if len(prefix) > len(matchedPrefix) && (prefix == "/" || r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/")) {
			targetURL = serviceURL
			matchedPrefix = prefix
		}
	}

	if targetURL == nil {
		http.Error(w, "Service not found", http.StatusNotFound)
		return
	}

	// Create a reverse proxy for the target service
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Strip the prefix from the path if it's not "/"
	if matchedPrefix != "/" {
		originalPath := r.URL.Path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, matchedPrefix)
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		log.Printf("Proxying %s -> %s%s (stripped prefix: %s)", originalPath, targetURL.String(), r.URL.Path, matchedPrefix)
	} else {
		log.Printf("Proxying %s -> %s%s", r.URL.Path, targetURL.String(), r.URL.Path)
	}

	proxy.ServeHTTP(w, r)
}

// Main entry point for the server command
func Main(args []string) error {
	// Default config path
	configPath := ".tesseract/server.yaml"

	// Parse arguments for custom config path
	for i, arg := range args {
		if arg == "--config" || arg == "-c" {
			if i+1 < len(args) {
				configPath = args[i+1]
			} else {
				log.Fatalf("--config flag requires a value")
			}
		}
	}

	loadServerConfig(configPath)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect {
			handleConnect(w, r)
		} else {
			handleHTTP(w, r)
		}
	})

	fmt.Println("Tesseract proxy server listening on :8443")
	fmt.Printf("Configuration loaded from: %s\n", configPath)
	fmt.Println("HTTP endpoints configured:")
	for prefix, url := range proxyMap.Http {
		fmt.Printf("  %s -> %s\n", prefix, url.String())
	}
	fmt.Println("TCP endpoints configured:")
	for token, endpoint := range proxyMap.Tcp {
		fmt.Printf("  %s -> %s:%d\n", token, endpoint.Host, endpoint.Port)
	}

	log.Fatal(http.ListenAndServe(":8443", nil))
	return nil
}
