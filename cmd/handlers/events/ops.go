package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bob-cd/wendy/pkg"
	"github.com/lispyclouds/climate"
	"github.com/urfave/cli/v3"
)

func streamEvents(ctx context.Context, r io.Reader, out io.Writer) error {
	rdr := pkg.NewSSEReader(r)

	for {
		msg, err := rdr.Next()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		var event pkg.Event
		if err = json.Unmarshal([]byte(msg.Data), &event); err != nil {
			slog.Warn("Unexpected event format", "event", msg.Data)
			continue
		}

		if _, err = fmt.Fprintf(out, "%+v\n", event); err != nil {
			return err
		}
	}
}

func EventsHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res, err := pkg.GetContext(ctx, pkg.FullUrl(data.Path))
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	defer res.Close()

	return streamEvents(ctx, res, os.Stdout)
}
