// Package main contains a go-orb client which utilizes middlewares.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/client"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/types"

	echoproto "github.com/go-orb/examples/rest/middleware/proto/echo"

	"github.com/go-orb/plugins/cli/urfave"
	mwlog "github.com/go-orb/plugins/client/middleware/log"
	orbclient "github.com/go-orb/plugins/client/orb"
	drpctransport "github.com/go-orb/plugins/client/orb_transport/drpc"
	grpctransport "github.com/go-orb/plugins/client/orb_transport/grpc"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/consul"
	"github.com/go-orb/plugins/registry/mdns"
)

func runner(
	ctx context.Context,
	logger log.Logger,
	clientWire client.Type,
) error {
	req := &echoproto.Req{Payload: []byte("Hello World")}

	protoClient := echoproto.NewEchoClient(clientWire)

	resp, err := protoClient.Echo(ctx, "orb.examples.rest.middleware.server", req)
	if err != nil {
		logger.Error("while requesting", "error", err)
		return err
	}

	if !slices.Equal(resp.GetPayload(), req.GetPayload()) {
		logger.Error("while requesting", "expected", req.GetPayload(), "got", resp.GetPayload())
		return errors.New("bad response")
	}

	return nil
}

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

	transports := orbclient.NewTransportRegistry()
	drpctransport.Register(transports)
	grpctransport.Register(transports)

	clientReg := client.NewRegistry()
	clientReg.RegisterMiddleware(mwlog.Name, mwlog.Provide)
	clientReg.RegisterPlugin(orbclient.Name, orbclient.Provider(orbclient.WithTransports(transports)))

	cliClient, err := clientReg.Provide(svcCtx, components, logger, reg, client.WithClientCodecs(codecReg))
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, func(ctx context.Context) error {
		return runner(ctx, logger, cliClient)
	})
}

func main() {
	app := cli.App{
		Name:     "orb.examples.rest.middleware.client",
		Version:  "",
		Usage:    "A foobar example app",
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
