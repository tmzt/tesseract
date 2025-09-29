package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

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

func serve() error {
	loadServerConfig()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect {
			handleConnect(w, r)
		} else {
			handleHTTP(w, r)
		}
	})

	fmt.Println("Tesseract proxy server listening on :8080")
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
