package pipelines

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/bob-cd/wendy/pkg"
	"github.com/lispyclouds/climate"
	"github.com/urfave/cli/v3"
)

func ListHandler(opts *cli.Command, _ []string, data climate.HandlerData) error {
	group := opts.String("group")
	name := opts.String("name")
	status := opts.String("status")

	params := url.Values{}
	if group != "" {
		params.Set("group", group)
	}
	if name != "" {
		params.Set("name", name)
	}
	if status != "" {
		params.Set("status", status)
	}

	res, err := pkg.Get(pkg.FullUrl(data.Path) + "?" + params.Encode())
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func streamLogs(ctx context.Context, r io.Reader, out io.Writer) error {
	rdr := bufio.NewReader(r)

	for {
		line, err := rdr.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			if _, werr := fmt.Fprintln(out, line); werr != nil {
				return werr
			}
		}
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func LogsHandler(opts *cli.Command, _ []string, data climate.HandlerData) error {
	follow := opts.Bool("follow")
	url := pkg.FullUrl(data.Path)

	if follow {
		url += "?follow=true"
	}

	if !follow {
		res, err := pkg.Get(url)
		if err != nil {
			return err
		}
		defer res.Close()

		_, err = io.Copy(os.Stdout, res)
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res, err := pkg.GetContext(ctx, url)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	defer res.Close()

	return streamLogs(ctx, res, os.Stdout)
}

func StartHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Post(pkg.FullUrl(data.Path), nil)
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func StopHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Post(pkg.FullUrl(data.Path), nil)
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func RunsHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Get(pkg.FullUrl(data.Path))
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func StatusHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Get(pkg.FullUrl(data.Path))
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func PauseHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Post(pkg.FullUrl(data.Path), nil)
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func UnpauseHandler(_ *cli.Command, _ []string, data climate.HandlerData) error {
	res, err := pkg.Post(pkg.FullUrl(data.Path), nil)
	if err != nil {
		return err
	}

	return pkg.ShowMessage(res)
}

func ArtifactFetchHandler(opts *cli.Command, _ []string, data climate.HandlerData) error {
	return pkg.Download(pkg.FullUrl(data.Path), opts.String("artifact-name")+".tar")
}
