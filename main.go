package main

import (
	"log"
	"os"

	"github.com/urfave/cli/v2"

	clientcmd "tesseract/cmd/client"
	configcmd "tesseract/cmd/config"
	servercmd "tesseract/cmd/server"
)

/// Tesseract Proxy - Implements a standard reverse proxy which exposes multiple
/// backend services via a single public endpoint. It also supports the CONNECT
/// method to allow tunneling of arbitrary TCP connections (e.g. for HTTPS).

/// This is useful to serve SSH or Kubernetes API connections via a single
/// public endpoint, without requiring direct access to the backend services.

func main() {
	app := &cli.App{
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
				Action: func(ctx *cli.Context) error {
					configPath := ctx.String("config")
					bindAddr := ctx.String("bind")
					return servercmd.Main([]string{"--config", configPath, "--bind", bindAddr})
				},
			},
			{
				Name:      "client",
				Usage:     "Connect to a service through the proxy",
				ArgsUsage: "<endpoint> <local_port> <token> <signed_token>",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging",
					},
				},
				Action: func(ctx *cli.Context) error {
					if ctx.NArg() < 4 {
						return cli.Exit("client command requires 4 arguments: <endpoint> <local_port> <token> <signed_token>", 1)
					}

					args := []string{
						ctx.Args().Get(0), // endpoint
						ctx.Args().Get(1), // local_port
						ctx.Args().Get(2), // token
						ctx.Args().Get(3), // signed_token
					}

					if ctx.Bool("verbose") {
						args = append([]string{"--verbose"}, args...)
					}

					return clientcmd.Main(args)
				},
			},
			{
				Name:  "config",
				Usage: "Manage configuration files",
				Subcommands: []*cli.Command{
					{
						Name:      "generate",
						Usage:     "Generate example configuration file",
						ArgsUsage: "[filename]",
						Flags: []cli.Flag{
							&cli.BoolFlag{
								Name:    "force",
								Aliases: []string{"f"},
								Usage:   "Overwrite existing configuration file",
							},
						},
						Action: func(ctx *cli.Context) error {
							filename := ".tesseract/server.yaml"
							if ctx.NArg() > 0 {
								filename = ctx.Args().Get(0)
							}

							args := []string{"generate", filename}
							if ctx.Bool("force") {
								args = append(args, "--force")
							}

							return configcmd.Main(args)
						},
					},
					{
						Name:      "validate",
						Usage:     "Validate configuration file",
						ArgsUsage: "[filename]",
						Action: func(ctx *cli.Context) error {
							filename := ".tesseract/server.yaml"
							if ctx.NArg() > 0 {
								filename = ctx.Args().Get(0)
							}
							return configcmd.Main([]string{"validate", filename})
						},
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
