// Package main contains a service for running tests on.
package main

import (
	"fmt"
	"os"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/server"
	"github.com/go-orb/go-orb/types"

	echoHandler "github.com/go-orb/examples/rest/middleware/handler/echo"
	echoProto "github.com/go-orb/examples/rest/middleware/proto/echo"

	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/lumberjack"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/consul"
	"github.com/go-orb/plugins/registry/mdns"
	mdrpc "github.com/go-orb/plugins/server/drpc"
	mgrpc "github.com/go-orb/plugins/server/grpc"
	mhttp "github.com/go-orb/plugins/server/http"
)

func run(appContext *cli.AppContext, args []string) error {
	codecReg := codecs.NewRegistry(jsoncodec.New(), protocodec.New(), yamlcodec.New())
	loader := config.NewLoader(codecReg, file.New(codecReg))

	svcCtx, err := cli.LoadSingleService(appContext, urfave.Parse, loader, args)
	if err != nil {
		return err
	}

	components := types.NewComponents()

	logger, err := log.NewRegistry(slog.Plugin, lumberjack.Plugin).Provide(svcCtx, components)
	if err != nil {
		return err
	}

	regFactory := registry.NewFactory(
		registry.PluginRegistration{Name: consul.Name, Factory: consul.Provide},
		registry.PluginRegistration{Name: mdns.Name, Factory: mdns.Provide},
	)

	reg, err := regFactory.Provide(svcCtx, components, logger, registry.WithCodecs(codecReg))
	if err != nil {
		return err
	}

	srvReg := server.NewRegistry()
	mdrpc.Register(srvReg)
	mgrpc.Register(srvReg)
	mhttp.Register(srvReg)

	hInstance := echoHandler.New(logger)
	hRegister := echoProto.RegisterEchoHandler(hInstance)
	srvReg.RegisterHandler(echoProto.HandlerEcho, hRegister)

	if _, err := srvReg.Provide(svcCtx, components, logger, reg, server.WithCodecs(codecReg)); err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, nil)
}

func main() {
	app := cli.App{
		Name:     "orb.examples.rest.middleware.server",
		Version:  "",
		Usage:    "An example app",
		NoAction: false,
		Flags: []*cli.Flag{
			{
				Name:        "log_level",
				Default:     "INFO",
				EnvVars:     []string{"LOG_LEVEL"},
				ConfigPaths: [][]string{{"logger", "level"}},
				Usage:       "Set the log level, one of TRACE, DEBUG, INFO, WARN, ERROR",
			},
		},
		Commands: []*cli.Command{},
	}

	appContext := cli.NewAppContext(&app)

	err := run(appContext, os.Args)
	appContext.Close()

	if err != nil {
		//nolint:forbidigo
		fmt.Printf("run error: %s\n", err)
		os.Exit(1)
	}
}
