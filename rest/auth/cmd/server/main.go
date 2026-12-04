// Package main contains a fake login server.
package main

import (
	"context"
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

	authHandler "github.com/go-orb/examples/rest/auth/handler/auth"
	authV1Proto "github.com/go-orb/examples/rest/auth/proto/auth_v1"

	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/consul"
	"github.com/go-orb/plugins/registry/mdns"
	mdrpc "github.com/go-orb/plugins/server/drpc"
)

func run(appContext *cli.AppContext, args []string) error {
	codecReg := codecs.NewRegistry(jsoncodec.New(), protocodec.New(), yamlcodec.New())
	loader := config.NewLoader(codecReg, file.New(codecReg))

	svcCtx, err := cli.LoadSingleService(appContext, urfave.Parse, loader, args)
	if err != nil {
		return err
	}

	components := types.NewComponents()

	logger, err := log.NewRegistry(slog.Plugin).Provide(svcCtx, components)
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

	srv, err := srvReg.Provide(
		svcCtx,
		components,
		logger,
		reg,
		server.WithCodecs(codecReg),
		server.WithEntrypointConfig("drpc", mdrpc.NewConfig()),
	)
	if err != nil {
		return err
	}

	hInstance := authHandler.New([]byte("thisIsAWellKnownSecretItCallsForHackMe"), logger)
	hRegister := authV1Proto.RegisterAuthHandler(hInstance)

	srv.GetEntrypoints().Range(func(_ string, entrypoint server.Entrypoint) bool {
		entrypoint.AddHandler(hRegister)
		return true
	})

	return orb.Run(svcCtx.Context(), components, logger, func(ctx context.Context) error {
		logger.Info("Started", "name", svcCtx.Name(), "version", svcCtx.Version())
		<-ctx.Done()
		logger.Info("Stopping", "name", svcCtx.Name(), "version", svcCtx.Version())

		return nil
	})
}

func main() {
	app := cli.App{
		Name:     "orb.examples.rest.auth.server",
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
