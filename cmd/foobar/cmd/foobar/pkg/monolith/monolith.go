// Package monolith implements the foobar example app.
package monolith

import (
	"fmt"

	service1 "github.com/go-orb/examples/cmd/foobar/service/service1/pkg/service"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"

	"github.com/go-orb/plugins/cli/urfave"
	"github.com/go-orb/plugins/codecs/goccyjson"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/slog"
)

// Name is the name of the app.
const Name = "foobar"

const cmdServer = "server"

// Version is the version of the app.
//
//nolint:gochecknoglobals
var Version = ""

// MainCommands returns commands specific to the monolith.
func MainCommands() []*cli.Command {
	return []*cli.Command{
		{
			Service: Name,
			Name:    cmdServer,
			Usage:   "Start the servers",
		},
		{
			Service: Name,
			Name:    "health",
			Usage:   "Check the health of the services",
		},
	}
}

func runService1(
	appContext *cli.AppContext,
	loader *config.Loader,
	logReg *log.Registry,
	appCfg cli.AppConfigData,
	flags []*cli.Flag,
	command []string,
) error {
	svcCtx, err := cli.LoadService(appContext, service1.Name, service1.Version, loader, appCfg, flags)
	if err != nil {
		return err
	}

	components := types.NewComponents()

	logger, err := logReg.ProvideWithServiceNameField(svcCtx, components)
	if err != nil {
		return err
	}

	return service1.Run(svcCtx, components, logger, command)
}

// Run parses CLI args and runs the selected foobar command.
func Run(appContext *cli.AppContext, args []string) error {
	codecReg := codecs.NewRegistry(goccyjson.New(), protocodec.New(), yamlcodec.New())
	loader := config.NewLoader(codecReg, file.New(codecReg))
	logReg := log.NewRegistry(slog.Plugin)

	appCfg, flags, err := cli.ParseApp(appContext, urfave.Parse, loader, args)
	if err != nil {
		return err
	}

	if len(appContext.SelectedCommand) == 0 {
		return nil
	}

	switch appContext.SelectedService {
	case service1.Name:
		cmd := appContext.SelectedCommand
		if len(cmd) > 1 {
			cmd = cmd[1:]
		}

		return runService1(appContext, loader, logReg, appCfg, flags, cmd)
	case Name:
		switch appContext.SelectedCommand[0] {
		case cmdServer:
			return runService1(appContext, loader, logReg, appCfg, flags, []string{cmdServer})
		case "health":
			return nil
		default:
			return fmt.Errorf("unknown action: %s", appContext.SelectedCommand[0])
		}
	default:
		return fmt.Errorf("unknown service: %s", appContext.SelectedService)
	}
}
