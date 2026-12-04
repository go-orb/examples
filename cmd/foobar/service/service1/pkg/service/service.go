// Package service implements the foobar.service1 service.
package service

import (
	"fmt"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"
)

// Name is the service name.
const Name = "foobar.service1"

// Version is the service version.
//
//nolint:gochecknoglobals
var Version = ""

// MainCommands returns the commands which get appended to the "main/monolith" App.
func MainCommands() []*cli.Command {
	return []*cli.Command{
		{
			Name:        "service1",
			Service:     Name,
			Category:    "service",
			Subcommands: Commands(),
			NoAction:    true,
		},
	}
}

// Commands returns commands specific to the service.
func Commands() []*cli.Command {
	return []*cli.Command{
		{
			Name:    "server",
			Service: Name,
			Usage:   fmt.Sprintf("Start the %s server", Name),
		},
		{
			Name:    "health",
			Service: Name,
			Usage:   fmt.Sprintf("Check the health of the %s service", Name),
		},
	}
}

// Run executes the requested command for service1.
func Run(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	command []string,
) error {
	if len(command) == 0 {
		return fmt.Errorf("missing action for %s", Name)
	}

	switch command[0] {
	case "server":
		return orb.Run(svcCtx.Context(), components, logger, nil)
	case "health":
		return nil
	default:
		return fmt.Errorf("unknown action: %s", command[0])
	}
}
