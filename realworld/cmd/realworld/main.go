// Package main implements the realworld example app.
package main

import (
	"fmt"
	"os"

	"github.com/go-orb/examples/realworld/cmd/realworld/pkg/monolith"
	lobbyservice "github.com/go-orb/examples/realworld/service/lobby/pkg/service"
	"github.com/go-orb/go-orb/cli"
)

func main() {
	app := cli.App{
		Name:     "realworld",
		Version:  "",
		Usage:    "A realworld example app",
		NoAction: true,
		Flags: []*cli.Flag{
			{
				Name:        "log_level",
				Default:     "INFO",
				EnvVars:     []string{"LOG_LEVEL"},
				ConfigPaths: [][]string{{"logger", "level"}},
				Usage:       "Set the log level, one of TRACE, DEBUG, INFO, WARN, ERROR",
			},
			{
				Name:        "registry",
				Default:     "mdns",
				EnvVars:     []string{"REGISTRY"},
				ConfigPaths: [][]string{{"registry", "plugin"}},
				Usage:       "Set the registry plugin, one of mdns, consul, memory",
			},
		},
		Commands: []*cli.Command{},

		HardcodedConfigs: []cli.HardcodedConfig{{Format: "yaml", Data: config}},
	}

	app.Commands = append(app.Commands, monolith.MainCommands()...)
	app.Commands = append(app.Commands, monolith.HTTPGatewayCommands()...)
	app.Commands = append(app.Commands, lobbyservice.MainCommands()...)

	appContext := cli.NewAppContext(&app)

	err := monolith.Run(appContext, os.Args)
	appContext.Close()

	if err != nil {
		//nolint:forbidigo
		fmt.Printf("run error: %s\n", err)
		os.Exit(1)
	}
}
