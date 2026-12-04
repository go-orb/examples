// Package monolith implements the realworld example app.
package monolith

import (
	"errors"
	"fmt"
	"sync"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/client"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/server"
	"github.com/go-orb/go-orb/types"

	"github.com/go-orb/plugins/cli/urfave"
	mwlog "github.com/go-orb/plugins/client/middleware/log"
	mwretry "github.com/go-orb/plugins/client/middleware/retry"
	orbclient "github.com/go-orb/plugins/client/orb"
	grpctransport "github.com/go-orb/plugins/client/orb_transport/grpc"
	memtransport "github.com/go-orb/plugins/client/orb_transport/memory"
	"github.com/go-orb/plugins/codecs/goccyjson"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/mdns"
	regmemory "github.com/go-orb/plugins/registry/memory"
	mgrpc "github.com/go-orb/plugins/server/grpc"
	srvmemory "github.com/go-orb/plugins/server/memory"

	lobbyservice "github.com/go-orb/examples/realworld/service/lobby/pkg/service"
	httpgatewayservice "github.com/go-orb/service/httpgateway/pkg/service"
)

// Name is the name of the app.
const Name = "realworld"

// HTTPGatewayName is the service name used for httpgateway inside the realworld monolith.
const HTTPGatewayName = "realworld.service.httpgateway"

// Version is the version of the app.
//
//nolint:gochecknoglobals
var Version = ""

const (
	cmdServer = "server"
	cmdHealth = "health"
)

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
			Name:    cmdHealth,
			Usage:   "Check the health of the services",
		},
	}
}

// HTTPGatewayCommands returns the monolith CLI commands for httpgateway under HTTPGatewayName.
func HTTPGatewayCommands() []*cli.Command {
	return httpgatewayservice.MainCommandsFor(HTTPGatewayName)
}

type stack struct {
	codecs     *codecs.Registry
	loader     *config.Loader
	regFactory *registry.Factory
	clientReg  *client.Registry
	srvReg     *server.Registry
	memBus     *client.MemoryBus
}

func newStack() *stack {
	codecReg := codecs.NewRegistry(goccyjson.New(), protocodec.New(), yamlcodec.New())
	loader := config.NewLoader(codecReg, file.New(codecReg))

	memRegStore := regmemory.NewStore()
	regFactory := registry.NewFactory(
		registry.PluginRegistration{Name: mdns.Name, Factory: mdns.Provide},
		registry.PluginRegistration{Name: regmemory.Name, Factory: regmemory.Provider(regmemory.WithStore(memRegStore))},
	)

	memBus := client.NewMemoryBus()

	transports := orbclient.NewTransportRegistry()
	grpctransport.Register(transports)
	memtransport.Register(transports)

	clientReg := client.NewRegistry()
	clientReg.RegisterMiddleware(mwlog.Name, mwlog.Provide)
	clientReg.RegisterMiddleware(mwretry.Name, mwretry.Provide)
	clientReg.RegisterPlugin(orbclient.Name, orbclient.Provider(orbclient.WithTransports(transports)))

	srvReg := server.NewRegistry()
	mgrpc.Register(srvReg)
	srvmemory.Register(srvReg, srvmemory.WithMemory(memBus))

	return &stack{
		codecs:     codecReg,
		loader:     loader,
		regFactory: regFactory,
		clientReg:  clientReg,
		srvReg:     srvReg,
		memBus:     memBus,
	}
}

type attachFunc func(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	cli client.Type,
	srv server.Server,
) error

func (s *stack) runService(
	appContext *cli.AppContext,
	serviceName string,
	serviceVersion string,
	appCfg cli.AppConfigData,
	flags []*cli.Flag,
	attach attachFunc,
) error {
	svcCtx, err := cli.LoadService(appContext, serviceName, serviceVersion, s.loader, appCfg, flags)
	if err != nil {
		return err
	}

	components := types.NewComponents()

	logger, err := log.NewRegistry(slog.Plugin).ProvideWithServiceNameField(svcCtx, components)
	if err != nil {
		return err
	}

	reg, err := s.regFactory.Provide(svcCtx, components, logger, registry.WithCodecs(s.codecs))
	if err != nil {
		return err
	}

	cliClient, err := s.clientReg.Provide(
		svcCtx,
		components,
		logger,
		reg,
		client.WithClientCodecs(s.codecs),
		client.WithClientMemory(s.memBus),
	)
	if err != nil {
		return err
	}

	srv, err := s.srvReg.Provide(svcCtx, components, logger, reg, server.WithCodecs(s.codecs))
	if err != nil {
		return err
	}

	err = attach(svcCtx, components, logger, cliClient, srv)
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, nil)
}

func (s *stack) runHTTPGateway(
	appContext *cli.AppContext,
	appCfg cli.AppConfigData,
	flags []*cli.Flag,
	command []string,
) error {
	if len(command) == 0 {
		return errors.New("missing action")
	}

	switch command[0] {
	case cmdHealth:
		return nil
	case cmdServer:
		return s.runService(appContext, HTTPGatewayName, Version, appCfg, flags, httpgatewayservice.Attach)
	default:
		return fmt.Errorf("unknown action: %s", command[0])
	}
}

func (s *stack) runLobby(
	appContext *cli.AppContext,
	appCfg cli.AppConfigData,
	flags []*cli.Flag,
	command []string,
) error {
	if len(command) == 0 {
		return errors.New("missing action")
	}

	switch command[0] {
	case cmdHealth:
		return nil
	case cmdServer:
		return s.runService(appContext, lobbyservice.Name, lobbyservice.Version, appCfg, flags,
			func(
				svcCtx *cli.ServiceContextWithConfig,
				components *types.Components,
				logger log.Logger,
				cli client.Type,
				srv server.Server,
			) error {
				return lobbyservice.Attach(svcCtx, components, logger, cli, srv, HTTPGatewayName)
			},
		)
	default:
		return fmt.Errorf("unknown action: %s", command[0])
	}
}

func (s *stack) runAll(appContext *cli.AppContext, appCfg cli.AppConfigData, flags []*cli.Flag) error {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)

	launch := func(fn func() error) {
		wg.Go(func() {
			err := fn()
			if err != nil {
				mu.Lock()

				errs = append(errs, err)

				mu.Unlock()

				appContext.Close()
			}
		})
	}

	launch(func() error { return s.runHTTPGateway(appContext, appCfg, flags, []string{cmdServer}) })
	launch(func() error { return s.runLobby(appContext, appCfg, flags, []string{cmdServer}) })

	wg.Wait()

	return errors.Join(errs...)
}

// Run parses CLI args and runs the selected realworld command.
func Run(appContext *cli.AppContext, args []string) error {
	s := newStack()

	appCfg, flags, err := cli.ParseApp(appContext, urfave.Parse, s.loader, args)
	if err != nil {
		return err
	}

	if len(appContext.SelectedCommand) == 0 {
		return nil
	}

	switch appContext.SelectedService {
	case HTTPGatewayName:
		return s.runHTTPGateway(appContext, appCfg, flags, appContext.SelectedCommand[1:])
	case lobbyservice.Name:
		return s.runLobby(appContext, appCfg, flags, appContext.SelectedCommand[1:])
	case Name:
		switch appContext.SelectedCommand[0] {
		case cmdServer:
			return s.runAll(appContext, appCfg, flags)
		case cmdHealth:
			return nil
		default:
			return fmt.Errorf("unknown action: %s", appContext.SelectedCommand[0])
		}
	default:
		return fmt.Errorf("unknown service: %s", appContext.SelectedService)
	}
}
