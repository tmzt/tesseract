package client

import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
)

// Main entry point for the client command
func Main(args []string) error {
	if len(args) < 4 {
		return fmt.Errorf("client command requires 4 arguments: <endpoint> <local_port> <token> <signed_token>")
	}

	endpoint := args[0]
	localPort := args[1]
	connectToken := args[2]
	signedToken := args[3]

	return runClient(endpoint, localPort, connectToken, signedToken)
}

// runClient establishes a tunnel through the proxy server to a backend service
func runClient(endpoint, localPort, connectToken, signedToken string) error {
	// Validate local port
	port, err := strconv.Atoi(localPort)
	if err != nil {
		return fmt.Errorf("invalid local port: %s", localPort)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("local port must be between 1 and 65535, got: %d", port)
	}

	// Start local listener
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", port, err)
	}
	defer listener.Close()

	log.Printf("Tesseract client listening on 127.0.0.1:%d", port)
	log.Printf("Tunneling to %s via connect token: %s", endpoint, connectToken)

	for {
		// Accept incoming connections
		localConn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		// Handle each connection in a goroutine
		go handleClientConnection(localConn, endpoint, connectToken, signedToken)
	}
}

func handleClientConnection(localConn net.Conn, endpoint, connectToken, signedToken string) {
	defer localConn.Close()

	// Create CONNECT request to the proxy
	proxyConn, err := establishTunnel(endpoint, connectToken, signedToken)
	if err != nil {
		log.Printf("Failed to establish tunnel: %v", err)
		return
	}
	defer proxyConn.Close()

	log.Printf("Tunnel established for connection from %s", localConn.RemoteAddr())

	// Start bidirectional copying
	done := make(chan struct{}, 2)

	// Copy from local to proxy
	go func() {
		defer func() { done <- struct{}{} }()
		io.Copy(proxyConn, localConn)
	}()

	// Copy from proxy to local
	go func() {
		defer func() { done <- struct{}{} }()
		io.Copy(localConn, proxyConn)
	}()

	// Wait for either direction to close
	<-done
	log.Printf("Connection closed for %s", localConn.RemoteAddr())
}

func establishTunnel(endpoint, connectToken, signedToken string) (net.Conn, error) {
	// Parse endpoint to extract port for validation
	_, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint format: %v", err)
	}

	// Establish TCP connection to the proxy
	proxyConn, err := net.Dial("tcp", endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to proxy: %v", err)
	}

	// Send CONNECT request
	connectRequest := fmt.Sprintf("CONNECT %s:%s HTTP/1.1\r\nHost: %s\r\n\r\n", connectToken, port, connectToken)

	// Include signed token in the path (as expected by the server)
	if signedToken != "" {
		// We need to send the CONNECT request with the signed token in the path
		connectRequest = fmt.Sprintf("CONNECT /%s HTTP/1.1\r\nHost: %s\r\n\r\n", signedToken, connectToken)
	}

	_, err = proxyConn.Write([]byte(connectRequest))
	if err != nil {
		proxyConn.Close()
		return nil, fmt.Errorf("failed to send CONNECT request: %v", err)
	}

	// Read response
	response := make([]byte, 1024)
	n, err := proxyConn.Read(response)
	if err != nil {
		proxyConn.Close()
		return nil, fmt.Errorf("failed to read CONNECT response: %v", err)
	}

	responseStr := string(response[:n])
	if !strings.Contains(responseStr, "200") {
		proxyConn.Close()
		return nil, fmt.Errorf("CONNECT request failed: %s", strings.TrimSpace(responseStr))
	}

	log.Printf("CONNECT successful: %s", strings.Split(responseStr, "\r\n")[0])
	return proxyConn, nil
}
