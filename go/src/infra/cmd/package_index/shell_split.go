// +build !windows

package main

import (
	"github.com/google/shlex"
)

// shellSplit splits cmd into a parsed list of args.
func shellSplit(cmd string) []string {
	r, err := shlex.Split(cmd)
	if err != nil {
		panic(err)
	}
	return r
}
