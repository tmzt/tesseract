package main

import (
	"log"
	"os"
)

/// Tesseract Proxy - Implements a standard reverse proxy which exposes multiple
/// backend services via a single public endpoint. It also supports the CONNECT
/// method to allow tunneling of arbitrary TCP connections (e.g. for HTTPS).

/// This is useful to serve SSH or Kubernetes API connections via a single
/// public endpoint, without requiring direct access to the backend services.

func usage() {
	log.Fatalf("Usage: %s <subcommand> [args...]\n\nSubcommands:\n  serve                                      Start the proxy server\n  client <endpoint> <local_port> <token> <signed_token>  Connect to a service through the proxy\n  config <generate|validate> [filename]     Generate example config or validate existing config\n", os.Args[0])
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		usage()
		return
	}

	subCommand := args[0]

	switch subCommand {
	case "serve":
		// // Load configuration
		// var err error
		// config, err = loadConfig("config.yaml")
		// if err != nil {
		// 	log.Fatalf("Failed to load config: %v", err)
		// }
		serve()
	case "client":
		if len(args) < 5 {
			log.Fatalf("client command requires 4 arguments: <endpoint> <local_port> <token> <signed_token>")
		}
		endpoint := args[1]
		localPort := args[2]
		connectToken := args[3]
		signedToken := args[4]
		client(endpoint, localPort, connectToken, signedToken)
	case "config":
		if len(args) < 2 {
			log.Fatalf("config command requires an action: generate or validate")
		}
		action := args[1]
		filename := "config.yaml"
		if len(args) > 2 {
			filename = args[2]
		}
		configCommand(action, filename)
	default:
		usage()
	}
}
