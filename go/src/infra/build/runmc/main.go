// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build linux

/*
Binary runmc is a tool to run command in machine resource mimicked container.

Usage:

	$ runmc [options] cmdline...
*/
package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
)

type multiFlag struct {
	v []string
}

func (p *multiFlag) String() string {
	return strings.Join(p.v, ",")
}

func (p *multiFlag) Set(v string) error {
	p.v = append(p.v, v)
	return nil
}

var (
	machineTypeFlag         = flag.String("machine_type", "", fmt.Sprintf("machine type (for cpus, memory). %q", slices.Sorted(maps.Keys(knownMachineTypes))))
	systemReservedMemGBFlag = flag.Int("system_reserved_mem_gb", 1, "system reserved `memory_size` in GB")
	swapGBFlag              = flag.Int("swap_gb", 1, "swap `space` in GB")
	diskTypeFlag            = flag.String("disk_type", "", fmt.Sprintf("disk type. %q", slices.Sorted(maps.Keys(knownDiskTypes))))
	diskSizeGBFlag          = flag.Int("disk_size_gb", 0, "`disk_size` in GB")
	properties              multiFlag
	setenvs                 multiFlag
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), `%s: command in machine resource mimicked container

Usage: %s [flags] <command line>
`,
			os.Args[0],
			os.Args[0])
		flag.PrintDefaults()
	}
	flag.Var(&properties, "p", "additional properties. see https://www.freedesktop.org/software/systemd/man/latest/systemd.resource-control.html")
	flag.Var(&setenvs, "E", "set environment variables to process. NAME, or NAME=VALUE")
	flag.Parse()
	err := run(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func run(ctx context.Context) error {
	args := []string{
		"systemd-run",
		"--same-dir",
		"--collect",
		"--wait",
		"--pty",
		"--user",
		"--json=pretty",
		"-p", "CPUAccounting=yes",
		"-p", "MemoryAccounting=yes",
		"-p", "IOAccounting=yes",
		"-p", "IPAccounting=yes",
	}
	m, ok := knownMachineTypes[*machineTypeFlag]
	if ok {
		fmt.Printf("mimic machine_type: %q (cpu=%d mem=%dGB)\n", *machineTypeFlag, m.CPUs, m.MemGB)
		if *diskTypeFlag == "" {
			*diskTypeFlag = m.DefaultDiskType
		}
		if *diskSizeGBFlag == 0 {
			*diskSizeGBFlag = m.DefaultDiskSizeGB
		}
		props, err := m.Properties(ctx, *systemReservedMemGBFlag, *swapGBFlag)
		if err != nil {
			return err
		}
		for _, p := range props {
			args = append(args, "-p", p)
		}
		d, ok := knownDiskTypes[*diskTypeFlag]
		if !ok {
			return fmt.Errorf("unknown disk_type=%q, known=%q", *diskTypeFlag, slices.Sorted(maps.Keys(knownDiskTypes)))
		}
		fmt.Printf("mimic disk:         %q %dGB\n", *diskTypeFlag, *diskSizeGBFlag)
		props, err = d.Properties(ctx, *diskSizeGBFlag)
		if err != nil {
			return err
		}
		for _, p := range props {
			args = append(args, "-p", p)
		}
	}
	for _, p := range properties.v {
		args = append(args, "-p", p)
	}
	for _, e := range setenvs.v {
		args = append(args, "-E", e)
	}
	fmt.Printf("running: %q\n", args)
	cmdline := flag.Args()
	if len(cmdline) == 0 {
		cmdline = []string{os.Getenv("SHELL")}
	}
	args = append(args, cmdline...)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
