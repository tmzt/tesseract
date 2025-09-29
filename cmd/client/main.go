package client

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"tesseract/common"
)

type ClientArgs struct {
	Endpoint       string
	LocalPort      int
	ConnectionName string
	Token          string
	Verbose        bool
}

type Client struct {
	keyOps    common.KeyOperations
	appConfig *common.AppConfig
	args      *ClientArgs
}

func NewClient(args *ClientArgs, appConfig *common.AppConfig) *Client {
	if args.Endpoint == "" {
		log.Fatal("Endpoint is required")
	}
	// if args.LocalPort < 1 || args.LocalPort > 65535 {
	// 	log.Fatalf("Local port must be between 1 and 65535, got: %d", args.LocalPort)
	// }
	if appConfig == nil {
		log.Fatal("AppConfig is required")
	}
	if appConfig.Security == nil {
		log.Fatal("AppConfig.Security is required")
	}

	keyOps := common.NewStandardKeyOperations(appConfig.Security)

	return &Client{
		keyOps:    keyOps,
		appConfig: appConfig,
		args:      args,
	}
}

// Run starts the client and listens for connections
func (c *Client) Run() error {
	args := c.args

	connectionToken := args.ConnectionName
	log.Printf("Client.Run(): connection token: %s", connectionToken)
	if connectionToken == "" {
		return fmt.Errorf("connect token is required")
	}

	clientConfig := c.appConfig.Client
	connectionConfig := clientConfig.GetConnectionConfig(connectionToken)
	log.Printf("Using connection config for connection token %s: %+v", connectionToken, connectionConfig)
	if connectionConfig != nil {
		args.LocalPort = connectionConfig.LocalPort
	}

	if args.LocalPort <= 0 || args.LocalPort > 65535 {
		return fmt.Errorf("invalid local port: %d", args.LocalPort)
	}

	if args.Token == "" && connectionConfig != nil {
		token, err := c.keyOps.GenerateToken()
		if err != nil {
			return fmt.Errorf("failed to generate token: %v", err)
		}
		args.Token = token
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", args.LocalPort))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", args.LocalPort, err)
	}
	defer listener.Close()

	log.Printf("Tesseract client listening on 127.0.0.1:%d", args.LocalPort)
	log.Printf("Tunneling to %s via connect token: %s", args.Endpoint, args.ConnectionName)

	if args.Verbose {
		log.Printf("Verbose logging enabled")
	}

	for {
		localConn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		go c.handleClientConnection(localConn)
	}
}

func (c *Client) handleClientConnection(localConn net.Conn) {
	defer localConn.Close()

	args := c.args
	proxyConn, err := c.establishTunnel(args.Endpoint, args.ConnectionName, args.Token)
	if err != nil {
		log.Printf("Failed to establish tunnel to %s: %v", args.Endpoint, err)
		return
	}
	defer proxyConn.Close()

	log.Printf("Tunnel established for connection from %s", localConn.RemoteAddr())

	done := make(chan struct{}, 2)
	go func() {
		defer func() { done <- struct{}{} }()
		io.Copy(proxyConn, localConn)
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		io.Copy(localConn, proxyConn)
	}()
	<-done
	log.Printf("Connection closed for %s", localConn.RemoteAddr())
}

func (c *Client) establishTunnel(endpoint, connectToken, signedToken string) (net.Conn, error) {
	_, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint format: %v", err)
	}
	proxyConn, err := net.Dial("tcp", endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to proxy: %v", err)
	}
	log.Printf("Connect token: %s", connectToken)
	log.Printf("Sending token: %s", signedToken)
	connectRequest := fmt.Sprintf("CONNECT %s:%s HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\n\r\n", connectToken, port, connectToken, signedToken)
	if signedToken != "" {
		connectRequest = fmt.Sprintf("CONNECT /%s HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\n\r\n", connectToken, connectToken, signedToken)
	}
	log.Printf("CONNECT request: %s", strings.TrimSpace(connectRequest))
	_, err = proxyConn.Write([]byte(connectRequest))
	if err != nil {
		proxyConn.Close()
		return nil, fmt.Errorf("failed to send CONNECT request: %v", err)
	}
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
