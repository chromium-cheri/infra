package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	ll "go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"

	"github.com/op/go-logging"
)

var (
	// Example format string. Everything except the message has a custom color
	// which is dependent on the log level. Many fields have a custom output
	// formatting too, eg. the time returns the hour down to the milli second.
	format = logging.MustStringFormatter(
		//`%{color}%{time:15:04:05.000} %{shortfunc} ▶ %{level:.4s} %{id:03x}%{color:reset} %{message}`,
		`%{time:15:04:05.999} %{shortfile:.15s}	%{level:-8s}	%{message}`,
	)
)

// closer function to perform closing something.
type closer func()

func createFile(ctx context.Context, dir, name string) (io.Writer, closer, error) {
	n := filepath.Join(dir, name)
	var closers []closer
	c := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
		closers = nil
	}
	f, err := os.Create(n)
	if err != nil {
		return nil, nil, err
	}
	closers = append(closers, func() {
		f.Close()
	})
	w := bufio.NewWriter(f)
	closers = append(closers, func() {
		w.Flush()
	})
	return w, c, nil
}

func prepareLogs(ctx context.Context, dir string) (ll.Logger, closer, error) {
	var closers []closer
	c := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
		closers = nil
	}
	// create files
	wi, ic, err := createFile(ctx, dir, "logs.info")
	if err != nil {
		c()
		return nil, nil, err
	}
	closers = append(closers, func() {
		ic()
	})
	wd, dc, err := createFile(ctx, dir, "logs.debug")
	if err != nil {
		c()
		return nil, nil, err
	}
	closers = append(closers, func() {
		dc()
	})

	// For demo purposes, create two backend for os.Stderr.
	biFile := logging.AddModuleLevel(
		logging.NewBackendFormatter(
			logging.NewLogBackend(wi, "", 0),
			format))
	biFile.SetLevel(logging.INFO, "")

	bdFile := logging.AddModuleLevel(
		logging.NewBackendFormatter(
			logging.NewLogBackend(wd, "", 0),
			format))
	bdFile.SetLevel(logging.DEBUG, "")

	biStd := logging.AddModuleLevel(
		logging.NewBackendFormatter(
			logging.NewLogBackend(os.Stderr, "", 0),
			format))
	biStd.SetLevel(logging.DEBUG, "")

	// Create logger and set backends.
	log := logging.MustGetLogger("")
	log.SetBackend(logging.SetBackend(biFile, bdFile, biStd))
	logCfg := gologger.LoggerConfig{Logger: log}
	l := logCfg.NewLogger(ctx)
	return l, c, nil
}

func main() {
	ctx := context.Background()
	rootDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	logs := filepath.Join(rootDir, "logs")
	os.RemoveAll(logs)
	if err := os.Mkdir(logs, 0755); err != nil {
		panic(err)
	}

	dutLogs := make(map[string]ll.Logger)

	ctx = ll.SetLevel(ctx, ll.Debug)
	l, c, err := prepareLogs(ctx, logs)
	if err != nil {
		panic(err)
	}
	defer c()
	dutLogs["-"] = l

	var closers []closer
	defer func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
		closers = nil
	}()
	for _, d := range []string{"dut1", "dut2", "dut3"} {
		dd := filepath.Join(logs, d)
		if err := os.Mkdir(dd, 0755); err != nil {
			panic(err)
		}
		dl, dc, err := prepareLogs(ctx, dd)
		if err != nil {
			panic(err)
		}
		closers = append(closers, func() {
			dc()
		})
		dutLogs[d] = dl
	}

	fmt.Println("---start---")
	for k, v := range dutLogs {
		myLogging(v, k)
	}
}

func myLogging(l ll.Logger, n string) {
	l.Infof("info level for: %q", n)
	l.Debugf("debug level for: %q", n)
	l.Warningf("warming level for: %q", n)
	l.Errorf("error level for: %q", n)
}
