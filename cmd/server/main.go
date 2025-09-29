package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"tesseract/common"
)

type ServerArgs struct {
	BindAddr string
}

type Server struct {
	keyOps    common.KeyOperations
	appConfig *common.AppConfig
	proxyMap  *common.ProxyMap

	bindAddr string
}

func NewServer(args *ServerArgs, appConfig *common.AppConfig) *Server {
	if args.BindAddr == "" {
		log.Fatal("Bind address is required")
	}

	if appConfig == nil {
		log.Fatal("AppConfig is required")
	}

	if appConfig.Security == nil {
		log.Fatal("AppConfig.Security is required")
	}

	if appConfig.Server == nil {
		log.Fatal("AppConfig.Server is required")
	}

	keyOps := common.NewStandardKeyOperations(appConfig.Security)

	proxyMap := appConfig.Server.ToProxyMap()

	return &Server{
		keyOps:    keyOps,
		appConfig: appConfig,
		proxyMap:  proxyMap,

		bindAddr: args.BindAddr,
	}
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	// Use the hostname as the "ConnectToken" and expect the signed token as the path
	connectToken := r.Host
	// signedToken := r.URL.Path[1:] // Remove leading '/'

	authHeader := r.Header.Get("Authorization")
	signedToken := strings.TrimPrefix(authHeader, "Bearer ")

	log.Printf("CONNECT request for %s with token %s", connectToken, signedToken)

	tcpEndpoint, exists := s.proxyMap.Tcp[connectToken]
	if !exists {
		log.Printf("No TCP endpoint found for token: %s", connectToken)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	addr := net.JoinHostPort(tcpEndpoint.Host, fmt.Sprintf("%d", tcpEndpoint.Port))

	log.Printf("Establishing tunnel to %s", addr)

	// Validate the JWT token using keyOps
	if err := s.keyOps.VerifyToken(signedToken); err != nil {
		log.Printf("Token validation failed: %v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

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

func (s *Server) handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Find the matching service based on path prefix
	var targetURL *url.URL
	var matchedPrefix string

	for prefix, serviceURL := range s.proxyMap.Http {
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
func (s *Server) Run() error {
	bindAddr := s.bindAddr
	serverConfig := s.appConfig.Server

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Received %s request for %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		if r.Method == http.MethodConnect {
			s.handleConnect(w, r)
		} else {
			s.handleHTTP(w, r)
		}
	})

	fmt.Printf("Tesseract proxy server listening on %s\n", bindAddr)
	fmt.Printf("Configuration loaded from: %s\n", common.ServerConfigPath)
	fmt.Println(serverConfig.Summarize())

	log.Printf("Proxy map: %s\n", s.proxyMap.Summarize())

	log.Fatal(http.ListenAndServe(bindAddr, nil))
	return nil
}
