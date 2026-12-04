// Package main contains a simple client example for an event run.
package main

import (
	"context"
	"fmt"
	"os"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/event"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"

	"github.com/go-orb/examples/event/simple/pb/user_new"
	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/event/natsjs"
	"github.com/go-orb/plugins/log/slog"
)

func runner(
	ctx context.Context,
	logger log.Logger,
	eventHandler event.Type,
) error {
	req := &user_new.Request{Name: "René"}

	resp, err := event.Request[user_new.Resp](ctx, eventHandler, "user.new", req)
	if err != nil {
		logger.Error("while requesting", "err", err)
		return fmt.Errorf("while requesting: %w", err)
	}

	logger.Info("New id for user", "name", resp.GetName(), "uuid", resp.GetUuid())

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

	logger, err := log.NewRegistry(slog.Plugin).ProvideWithServiceNameField(svcCtx, components)
	if err != nil {
		return err
	}

	eventReg := event.NewRegistry()
	eventReg.Register(natsjs.Name, natsjs.Provide)

	eventHandler, err := eventReg.Provide(svcCtx, components, logger, event.WithCodecs(codecReg))
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, func(ctx context.Context) error {
		return runner(ctx, logger, eventHandler)
	})
}

func main() {
	app := cli.App{
		Name:     "request",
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
