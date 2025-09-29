package main

import (
	"log"
	"os"
	"time"

	"github.com/urfave/cli/v2"

	configcmd "tesseract/cmd/config"
	servercmd "tesseract/cmd/server"
	"tesseract/configs"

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
					bindAddr := ctx.String("bind")
					appConfig := configs.LoadAppConfig()
					server := servercmd.NewServer(&servercmd.ServerArgs{
						BindAddr: bindAddr,
					}, appConfig)
					return server.Run()
				},
			},
			{
				Name:  "client",
				Usage: "Connect to a service through the proxy",
				// ArgsUsage: "<endpoint> <local_port> <token> <signed_token>",
				ArgsUsage: "<connection or all>",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging",
					},
				},
				Action: func(ctx *cli.Context) error {
					// if ctx.NArg() < 4 {
					// 	return cli.Exit("client command requires 4 arguments: <endpoint> <local_port> <token> <signed_token>", 1)
					// }

					// args := []string{
					// 	ctx.Args().Get(0), // endpoint
					// 	ctx.Args().Get(1), // local_port
					// 	ctx.Args().Get(2), // token
					// 	ctx.Args().Get(3), // signed_token
					// }

					// if ctx.Bool("verbose") {
					// 	args = append([]string{"--verbose"}, args...)
					// }

					// return clientcmd.Main(args)

					// client := clientcmd.NewClient(&clientcmd.ClientArgs{
					// 	Verbose: ctx.Bool("verbose"),
					// })
					// return client.Main(ctx.Args().Slice())
					panic("Client command not yet implemented")
					return nil
				},
			},
			configcmd.ConfigCommand(defaultKeyOps),
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
