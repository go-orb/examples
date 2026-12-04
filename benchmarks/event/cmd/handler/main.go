// Package main contains a handler/server for benchmarking events.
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

	"github.com/go-orb/examples/benchmarks/event/pb/echo"
	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/event/natsjs"
	"github.com/go-orb/plugins/log/slog"
)

func run(appContext *cli.AppContext, args []string) error {
	codecReg := codecs.NewRegistry(jsoncodec.New(), protocodec.New())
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

	eventReg := event.NewRegistry()
	eventReg.Register(natsjs.Name, natsjs.Provide)

	eventHandler, err := eventReg.Provide(svcCtx, components, logger, event.WithCodecs(codecReg))
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, func(ctx context.Context) error {
		echoHandler := func(_ context.Context, req *echo.Req) (*echo.Resp, error) {
			return &echo.Resp{Payload: req.GetPayload()}, nil
		}

		event.HandleRequest(ctx, eventHandler, "echo.echo", echoHandler)

		<-ctx.Done()

		return nil
	})
}

func main() {
	app := cli.App{
		Name:     "benchmarks.event.handler",
		Version:  "",
		Usage:    "A event benchmarking handler",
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
