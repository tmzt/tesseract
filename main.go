package main

import (
	"log"
	"os"

	clientcmd "tesseract/cmd/client"
	configcmd "tesseract/cmd/config"
	servercmd "tesseract/cmd/server"
)

/// Tesseract Proxy - Implements a standard reverse proxy which exposes multiple
/// backend services via a single public endpoint. It also supports the CONNECT
/// method to allow tunneling of arbitrary TCP connections (e.g. for HTTPS).

/// This is useful to serve SSH or Kubernetes API connections via a single
/// public endpoint, without requiring direct access to the backend services.

func usage() {
	log.Fatalf("Usage: %s <subcommand> [args...]\n\nSubcommands:\n  serve [--config path]                     Start the proxy server\n  client <endpoint> <local_port> <token> <signed_token>  Connect to a service through the proxy\n  config <generate|validate> [filename]     Generate example config or validate existing config\n", os.Args[0])
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		usage()
		return
	}

	subCommand := args[0]
	subArgs := args[1:]

	switch subCommand {
	case "serve":
		err := servercmd.Main(subArgs)
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	case "client":
		err := clientcmd.Main(subArgs)
		if err != nil {
			log.Fatalf("Client error: %v", err)
		}
	case "config":
		err := configcmd.Main(subArgs)
		if err != nil {
			log.Fatalf("Config error: %v", err)
		}
	default:
		usage()
	}
}
