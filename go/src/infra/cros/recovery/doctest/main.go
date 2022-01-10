package main

import (
	"context"
	"fmt"
	"strings"

	"infra/cros/docker"
)

const (
	// image = "gcr.io/chromeos-bot/cros-provision:8831746311025430993"
	image = "us-docker.pkg.dev/chromeos-partner-moblab/common-core/servod:release"
)

func main() {
	ctx := context.Background()
	name := "otabek1"
	dc, err := docker.NewClient(ctx, name, 9999)
	if err != nil {
		panic(err)
	}
	fmt.Printf("---Client created\n")
	err = dc.PrintAllContainers(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("---Printed all images\n")
	err = dc.PullImage(ctx, image)
	if err != nil {
		panic(err)
	}
	fmt.Printf("---Images pulled\n")
	defer func() {
		fmt.Printf("---Finishing\n")
		err = dc.StopContainer(ctx, name)
		if err != nil {
			panic(err)
		}
		fmt.Printf("---Images Stopped\n")
	}()
	os, es, err := dc.StartContainer(ctx, docker.DockerStartArgs{
		Detached:  true,
		ImageName: image,
		Name:      name,
		Ports: map[string]string{
			"90": "2289",
		},
		EnvVar: map[string]string{
			"PORT":     "9999",
			"BOARD":    "eve",
			"MODEL":    "eve",
			"SERIAL":   "C1234567",
			"DUAL_V4":  "1",
			"CONFIG":   "cr50",
			"REC_MODE": "1",
		},
		Volumes: map[string]string{
			"/dev": "/dev",
		},
		Privileged: true,
		// Exec:       "tail -f /dev/null",
		Exec: []string{"/start_servod.sh"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("---Container started\n")
	fmt.Printf("---Container started out: %s \n", os)
	fmt.Printf("---Container started err: %s \n", es)
	up, err := dc.ContainerIsUp(ctx, name)
	if err != nil {
		panic(err)
	}
	if up {
		fmt.Printf("---Container is up\n")
	} else {
		fmt.Printf("---Container is down\n")
	}
	fdiskOutput, err := dc.ExecContainer(ctx, "whoami")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Output who: %s\n", fdiskOutput)
	fdiskOutput, err = dc.ExecContainer(ctx, "env")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Output env: %s\n", fdiskOutput)
	fdiskOutput, err = dc.ExecContainer(ctx, "cat", "/etc/os-release")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Output cat: %s\n", fdiskOutput)
	if false {
		fdiskOutput, err = dc.ExecContainer(ctx, "dut-control", "serialname")
		if err != nil {
			panic(err)
		}
		fmt.Printf("Output cat: %s\n", fdiskOutput)
		fdiskOutput, err = dc.ExecContainer(ctx, "dut-control", "image_usbkey_dev")
		if err != nil {
			panic(err)
		}
		fmt.Printf("Output cat: %s\n", fdiskOutput)
		path := strings.Split(strings.TrimSpace(string(fdiskOutput)), ":")[1]
		if err != nil {
			panic(err)
		}
		fmt.Printf("USB key path : %v\n", path)
		fdiskOutput, err = dc.ExecContainer(ctx, "fdisk", "-l", path)
		fmt.Printf("Output cat: %s\n", fdiskOutput)
		fmt.Printf("Output err: %v\n", err)
	}
}

//  CGO_ENABLED=0 GOOS=linux go build && scp mytest moblab@100.90.28.95:/config
// docker cp mytest drone:/tmp/ &&  docker exec -it drone /tmp/mytest
//  CGO_ENABLED=0 GOOS=linux go build && scp mytest moblab@100.90.30.160:/config && ssh moblab@100.90.30.160 docker cp mytest drone:/tmp/ && ssh moblab@100.90.30.160 docker exec -it drone /tmp/mytest
