// Package main contains a simple handler/server example for an event run.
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
	"github.com/lithammer/shortuuid/v3"

	"github.com/go-orb/examples/event/simple/pb/user_new"
	"github.com/go-orb/plugins/cli/urfave"
	jsoncodec "github.com/go-orb/plugins/codecs/json"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/event/natsjs"
	"github.com/go-orb/plugins/log/slog"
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

	eventReg := event.NewRegistry()
	eventReg.Register(natsjs.Name, natsjs.Provide)

	eventHandler, err := eventReg.Provide(svcCtx, components, logger, event.WithCodecs(codecReg))
	if err != nil {
		return err
	}

	return orb.Run(svcCtx.Context(), components, logger, func(ctx context.Context) error {
		b, err := loader.Dump(codecs.MimeYAML, svcCtx.Config())
		if err != nil {
			return err
		}

		//nolint:forbidigo
		fmt.Println(string(b))

		userNewHandler := func(_ context.Context, req *user_new.Request) (*user_new.Resp, error) {
			return &user_new.Resp{Name: req.GetName(), Uuid: shortuuid.New()}, nil
		}

		event.HandleRequest(ctx, eventHandler, "user.new", userNewHandler)

		<-ctx.Done()

		return nil
	})
}

func main() {
	app := cli.App{
		Name:     "handler",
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
