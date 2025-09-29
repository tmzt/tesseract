package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	configcmd "tesseract/cmd/config"
	servercmd "tesseract/cmd/server"
	"tesseract/configs"

	"tesseract/cmd/client"
	"tesseract/crypto"
)

/// Tesseract Proxy - Implements a standard reverse proxy which exposes multiple
/// backend services via a single public endpoint. It also supports the CONNECT
/// method to allow tunneling of arbitrary TCP connections (e.g. for HTTPS).

/// This is useful to serve SSH or Kubernetes API connections via a single
/// public endpoint, without requiring direct access to the backend services.

func main() {

	defaultSecurityConfig := &configs.SecurityConfig{
		TokenExpiration: 1 * time.Hour,
	}
	defaultKeyOps := crypto.NewStandardKeyOperations(defaultSecurityConfig)

	app := &cli.Command{
		Name:  "tesseract",
		Usage: "A reverse proxy with tunneling support",
		Description: `Tesseract is a reverse proxy that exposes multiple backend services via a single 
public endpoint. It supports both HTTP reverse proxying and TCP tunneling via 
the CONNECT method for services like SSH and Kubernetes API.`,
		Version: "1.0.0",
		Commands: []*cli.Command{
			{
				Name:  "serve",
				Usage: "Start the proxy server",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Value:   ".tesseract/server.yaml",
						Usage:   "Path to server configuration file",
					},
					&cli.StringFlag{
						Name:    "bind",
						Aliases: []string{"b"},
						Value:   ":8443",
						Usage:   "Address to bind server to",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					bindAddr := cmd.String("bind")
					appConfig := configs.LoadAppConfig()
					server := servercmd.NewServer(&servercmd.ServerArgs{
						BindAddr: bindAddr,
					}, appConfig)
					return server.Run()
				},
			},
			{
				Name:      "client",
				Usage:     "Connect to a service through the proxy",
				ArgsUsage: "<connection_name> <local_port> <signed_token>",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging",
					},
					&cli.StringFlag{
						Name:  "endpoint",
						Value: "localhost:8443",
						Usage: "Service endpoint",
					},
				},
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name: "connection_name",
						// Usage: "Connection name to connect to, or 'all' to connect to all services (all if omitted)",
						// Usage: "Authentication token (required)",
					},
					&cli.IntArg{
						Name: "local_port",
						// Usage: "Local port to listen on (required)",
					},
					&cli.StringArg{
						Name: "signed_token",
						// Usage: "Signed authentication token (required)",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					clientArgs := &client.ClientArgs{}
					clientArgs.Verbose = cmd.Bool("verbose")
					clientArgs.Endpoint = cmd.String("endpoint")

					connectToken := cmd.StringArg("connection_name")

					if connectToken != "" && !strings.EqualFold(connectToken, "all") {
						log.Printf("Using connection name: %s", connectToken)
						clientArgs.ConnectToken = connectToken
					}

					if v := cmd.IntArg("local_port"); v != 0 {
						clientArgs.LocalPort = v
					}

					if v := cmd.StringArg("signed_token"); v != "" {
						clientArgs.SignedToken = v
					}

					log.Printf("Client args: %+v", clientArgs)

					appConfig := configs.LoadAppConfig()
					clientInstance := client.NewClient(clientArgs, appConfig)
					return clientInstance.Run()
				},
			},
			configcmd.ConfigCommand(defaultKeyOps),
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
