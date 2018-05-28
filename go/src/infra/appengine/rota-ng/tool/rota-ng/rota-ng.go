// Binary rota-ng contain functionality for maintenance of the rota-ng service.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"infra/appengine/rota-ng/tool/rota-ng/commands"

	"github.com/golang/glog"
	"github.com/google/goterm/term"
	"github.com/urfave/cli"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func main() {
	app := cli.NewApp()

	ctx := context.Background()

	var serverURL string
	app.Flags = []cli.Flag{
		cli.StringFlag{
			Name:        "server, s",
			Value:       "https://localhost:8080",
			Usage:       "URL for the Server",
			Destination: &serverURL,
		},
	}
	app.Commands = []cli.Command{
		{
			Name:  "upload",
			Usage: "Converts and uploads JSON sheriff rota files to the rota-ng service",
			Action: func(c *cli.Context) error {
				if c.NArg() < 1 {
					return status.Errorf(codes.InvalidArgument, "Need one or more JSON rotation files")
				}
				for _, arg := range c.Args() {
					file, err := os.Open(arg)
					if err != nil {
						glog.Warningf("Open of file: %q failed: %v", arg, err)
						continue
					}
					defer func() {
						if err := file.Close(); err != nil {
							glog.Errorf("file.Close() failed: %v", err)
						}
					}()
					_, fileName := filepath.Split(arg)
					if err := commands.LegacyUpload(serverURL, fileName, file); err != nil {
						fmt.Println(term.Yellowf("Upload of file: %q failed: %v", arg, err))
						continue
					}
					fmt.Println(term.Greenf("File: %q uploaded", fileName))
				}
				return nil
			},
		}, {
			Name:  "cal",
			Usage: "Prints all events in the calendar",
			Subcommands: []cli.Command{
				{
					Name:  "list",
					Usage: "List the calendar events",
					Action: func(c *cli.Context) error {
						if err := commands.ListEvents(ctx); err != nil {
							return err
						}
						return nil
					},
				}, {
					Name:  "add",
					Usage: "Add new event to the calendar",
					Flags: []cli.Flag{
						cli.StringFlag{
							Name:  "start",
							Value: time.Now().Format(time.RFC3339),
						},
						cli.DurationFlag{
							Name:  "duration",
							Value: 2 * time.Hour,
						},
					},
					Action: func(c *cli.Context) error {
						title := "Le Title"
						if c.NArg() > 0 {
							title = c.Args().First()
						}
						start, err := time.Parse(time.RFC3339, c.String("start"))
						if err != nil {
							return err
						}
						if err := commands.AddEvent(ctx, title, start, c.Duration("duration")); err != nil {
							return err
						}
						return nil
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		glog.Exit(err)
	}
}
