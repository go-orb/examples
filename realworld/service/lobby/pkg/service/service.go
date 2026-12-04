// Package service implements the realworld.service.lobby service.
package service

import (
	"fmt"

	"github.com/go-orb/examples/realworld/service/lobby/pkg/handler"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/client"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/server"
	"github.com/go-orb/go-orb/types"
	httpgateway "github.com/go-orb/service/httpgateway"
)

// Name is the service name.
const Name = "realworld.service.lobby"

// Version is the service version.
//
//nolint:gochecknoglobals
var Version = ""

// MainCommands returns the commands which get appended to the "main/monolith" App.
func MainCommands() []*cli.Command {
	return []*cli.Command{
		{
			Name:        "lobby",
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

// Attach wires the lobby handler into the service's components.
// It depends solely on go-orb interfaces and never imports concrete plugin packages.
func Attach(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	cli client.Type,
	srv server.Server,
	httpGatewayName string,
) error {
	hgClient := httpgateway.New(httpGatewayName, cli)

	h, err := handler.Provide(svcCtx.ServiceContext, logger, cli, hgClient, srv)
	if err != nil {
		return err
	}

	return components.Add(h, types.PriorityHandler)
}
