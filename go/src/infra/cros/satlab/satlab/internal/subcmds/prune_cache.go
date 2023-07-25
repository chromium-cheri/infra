// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package subcmds

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/maruel/subcommands"
)

var PruneCmd = &subcommands.Command{
	UsageLine: `prune_cache`,
	ShortDesc: `Clears cache memory downloaded by the Artifact Downloader`,
	CommandRun: func() subcommands.CommandRun {
		c := &prune_base{}
		return c
	},
}

// prune_base is a placeholder for prune_cache command.
type prune_base struct {
	subcommands.CommandRunBase
}

// Permission to clean cache memory.
func askConfirmation(s string) bool {

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("%s [y/n]: ", s)

		response, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		response = strings.ToLower(strings.TrimSpace(response))

		if response == "y" || response == "yes" {
			return true
		} else if response == "n" || response == "no" {
			return false
		}
	}

}

// Cleaning cache memory for Artufact downloader.
func cleanVolume() {

	cli, err := client.NewClientWithOpts(client.FromEnv)

	if err != nil {
		fmt.Printf("Failed to create Docker client: %v\n", err)
	}

	containerVolume := "default_cache"

	// Shell command to clean folder contents.
	command := []string{"sh", "-c", "rm -rf /_data/*"}

	// Creating a container and binding it to data folder present in default_cache.
	resp, err := cli.ContainerCreate(context.Background(), &container.Config{

		Image: "nginx",
		Cmd:   command,
	}, &container.HostConfig{
		Binds: []string{fmt.Sprintf("%s:/_data", containerVolume)},
	}, nil, nil, "")
	if err != nil {
		log.Fatal(err)
	}

	// Running a created container.
	err = cli.ContainerStart(context.Background(), resp.ID, types.ContainerStartOptions{})
	if err != nil {
		log.Fatal(err)
	}

	// Waiting for the process to complete.
	statusCh, errCh := cli.ContainerWait(context.Background(), resp.ID, container.WaitConditionNotRunning)
	select {
	case <-statusCh:
	case err := <-errCh:
		if err != nil {
			log.Fatal(err)
		}
	}

	// Removing the container.
	err = cli.ContainerRemove(context.Background(), resp.ID, types.ContainerRemoveOptions{})
	if err != nil {
		log.Fatal(err)
	}

}

// Run runs the command, asks for a confirmation prints the message and returns an exit status.
func (c *prune_base) Run(a subcommands.Application, args []string, env subcommands.Env) int {

	r := askConfirmation("Are you sure you want to clean all the cache?")

	if r {
		fmt.Println("Please wait....")
		cleanVolume()
	} else {
		fmt.Println("Good Bye..")
	}

	return 1
}
