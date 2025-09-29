package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"tesseract/common"

	"github.com/urfave/cli/v3"
)

type ConfigOperations[T any] interface {
	Validate(config *T) error
	NewDefaultConfig() *T
}

type ConfigCommands struct {
	keyOps common.KeyOperations
}

func NewConfigCommands(keyOps common.KeyOperations) *ConfigCommands {
	return &ConfigCommands{
		keyOps: keyOps,
	}
}

func makeConfigSubcommand[T any](name, shortName, defaultFilename string, ops ConfigOperations[T]) *cli.Command {
	return &cli.Command{
		Name:    name,
		Aliases: []string{shortName},
		Usage:   fmt.Sprintf("Manage %s configuration", name),
		Flags:   []cli.Flag{},
		Commands: []*cli.Command{
			makeConfigGenerateSubcommand("generate", name, "gen", defaultFilename, ops),
			makeConfigValidateSubcommand("validate", name, "v", defaultFilename, ops),
		},
	}
}

func makeConfigGenerateSubcommand[T any](cmdName, name, shortName, defaultFilename string, ops ConfigOperations[T]) *cli.Command {
	return &cli.Command{
		Name:    cmdName,
		Aliases: []string{shortName},
		Usage:   fmt.Sprintf("Generate example %s configuration", name),
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "force",
				Aliases: []string{"f"},
				Usage:   fmt.Sprintf("Overwrite existing %s configuration file", name),
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			filename := defaultFilename

			// if cmd.NArg() > 0 {
			// 	filename = cmd.Args().Get(0)
			// }

			if cmd.Bool("force") {
				// Force flag is set, handle accordingly
			}

			config := ops.NewDefaultConfig()

			if common.FileExists(filename) && !cmd.Bool("force") {
				log.Fatalf("Config file %s already exists. Use --force to overwrite.", filename)
			}

			if err := common.SaveConfig[T](filename, config); err != nil {
				log.Fatalf("Failed to save config file %s: %v", filename, err)
			}

			log.Printf("Generated example %s configuration at %s", name, filename)
			return nil
		},
	}
}

func makeConfigValidateSubcommand[T any](cmdName, name, cmdAlias, defaultFilename string, ops ConfigOperations[T]) *cli.Command {
	return &cli.Command{
		Name:      cmdName,
		Aliases:   []string{cmdAlias},
		Usage:     fmt.Sprintf("Validate %s configuration", name),
		ArgsUsage: "[filename]",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			filename := defaultFilename
			if cmd.NArg() > 0 {
				filename = cmd.Args().Get(0)
			}

			config, err := common.LoadConfig[T](filename)
			if err != nil {
				if os.IsNotExist(err) {
					log.Fatalf("Config file %s does not exist", filename)
				} else {
					log.Fatalf("Failed to load config file %s: %v", filename, err)
				}
			}

			log.Printf("Loaded %s configuration from %s", name, filename)
			log.Printf("Validating %s configuration...", name)

			return ops.Validate(config)
		},
	}
}

// ConfigCommand returns the urfave/cli Command for the config subcommand tree
func ConfigCommand(keyOps common.KeyOperations) *cli.Command {
	serverConfigOps := &ServerConfigOperations{}
	clientConfigOps := &ClientConfigOperations{}
	securityConfigOps := &SecurityConfigOperations{}

	return &cli.Command{
		Name:  "config",
		Usage: "Manage configuration files",
		Commands: []*cli.Command{
			makeConfigSubcommand("server", "s", ".tesseract/server.yaml", serverConfigOps),
			makeConfigSubcommand("client", "c", ".tesseract/client.yaml", clientConfigOps),
			makeConfigSubcommand("security", "sec", ".tesseract/security.yaml", securityConfigOps),

			&cli.Command{
				Name:  "generate",
				Usage: "Generate example configuration files",
				Commands: []*cli.Command{
					makeConfigGenerateSubcommand("server", "server", "s", ".tesseract/server.yaml", serverConfigOps),
					makeConfigGenerateSubcommand("client", "client", "c", ".tesseract/client.yaml", clientConfigOps),
					makeConfigGenerateSubcommand("security", "security", "sec", ".tesseract/security.yaml", securityConfigOps),
				},
			},
			&cli.Command{
				Name:  "validate",
				Usage: "Validate configuration files",
				Commands: []*cli.Command{
					makeConfigValidateSubcommand("server", "server", "s", ".tesseract/server.yaml", serverConfigOps),
					makeConfigValidateSubcommand("client", "client", "c", ".tesseract/client.yaml", clientConfigOps),
					makeConfigValidateSubcommand("security", "security", "sec", ".tesseract/security.yaml", securityConfigOps),
				},
			},
		},
	}
}

func strPtr(s string) *string {
	return &s
}
