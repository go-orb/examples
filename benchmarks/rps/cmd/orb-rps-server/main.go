// Package main contains an RPS benchmarking server.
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

	"github.com/go-orb/examples/benchmarks/rps/handler/echo"
	proto "github.com/go-orb/examples/benchmarks/rps/proto/echo"
	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/lumberjack"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/consul"
	"github.com/go-orb/plugins/registry/mdns"
	"github.com/go-orb/plugins/server/drpc"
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
	drpc.Register(srvReg)
	mgrpc.Register(srvReg)
	mhttp.Register(srvReg)

	hInstance := new(echo.Handler)
	hRegister := proto.RegisterEchoHandler(hInstance)

	_, err = srvReg.Provide(
		svcCtx,
		components,
		logger,
		reg,
		server.WithCodecs(codecReg),
		server.WithEntrypointConfig("grpc", mgrpc.NewConfig(
			mgrpc.WithInsecure(),
			mgrpc.WithHandlers(hRegister),
			mgrpc.WithReflection(true),
		)),
		server.WithEntrypointConfig("grpcs", mgrpc.NewConfig(
			mgrpc.WithHandlers(hRegister),
			mgrpc.WithReflection(true),
		)),
		server.WithEntrypointConfig("http", mhttp.NewConfig(
			mhttp.WithInsecure(),
			mhttp.WithHandlers(hRegister),
		)),
		server.WithEntrypointConfig("https", mhttp.NewConfig(
			mhttp.WithDisableHTTP2(),
			mhttp.WithHandlers(hRegister),
		)),
		server.WithEntrypointConfig("h2c", mhttp.NewConfig(
			mhttp.WithInsecure(),
			mhttp.WithAllowH2C(),
			mhttp.WithHandlers(hRegister),
		)),
		server.WithEntrypointConfig("http2", mhttp.NewConfig(
			mhttp.WithHandlers(hRegister),
		)),
		server.WithEntrypointConfig("http3", mhttp.NewConfig(
			mhttp.WithHTTP3(),
			mhttp.WithHandlers(hRegister),
		)),
		server.WithEntrypointConfig("drpc", drpc.NewConfig(
			drpc.WithHandlers(hRegister),
		)),
	)
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, nil)
}

func main() {
	app := cli.App{
		Name:     "benchmarks.rps.server",
		Version:  "",
		Usage:    "A rps benchmarking server",
		NoAction: false,
		Flags: []*cli.Flag{
			{
				Name:        "registry",
				Default:     registry.DefaultRegistry,
				EnvVars:     []string{"REGISTRY"},
				ConfigPaths: [][]string{{"registry", "plugin"}},
				Usage:       "Set the registry plugin, one of mdns, consul, memory",
			},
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
