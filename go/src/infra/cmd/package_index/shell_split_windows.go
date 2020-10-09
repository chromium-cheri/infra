package main

/*
import (
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

// shellSplit splits cmd into a parsed list of args.
func shellSplit(cmd string) []string {
	if runtime.GOOS != "windows" {
		panic("should only be run on windows")
	}

	u, err := windows.UTF16PtrFromString(cmd)
	if err != nil {
		panic(err)
	}

	argc := int32(0)
	argv, err := syscall.CommandLineToArgv(u, &argc)
	if err != nil {
		panic(err)
	}

	args := []string{}
	for _, arg := range argv {
		u16 := arg[:]
		args = append(args, windows.UTF16ToString(u16))
	}

	return args
}
*/
