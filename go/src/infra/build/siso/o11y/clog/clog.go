// Package clog is a wrapper around Cloud logging and glog.
// TODO(b/267575656): It just delegates to glog for now. Add Cloud Logging integration.
package clog

import (
	"context"
	"fmt"

	"github.com/golang/glog"
)

// Infof logs at warning log level in the manner of fmt.Printf.
func Infof(ctx context.Context, format string, args ...interface{}) {
	glog.InfoDepth(1, fmt.Sprintf(format, args...))
}

// Warningf logs at warning log level in the manner of fmt.Printf.
func Warningf(ctx context.Context, format string, args ...interface{}) {
	glog.WarningDepth(1, fmt.Sprintf(format, args...))
}

// Errorf logs at error log level in the manner of fmt.Printf.
func Errorf(ctx context.Context, format string, args ...interface{}) {
	glog.ErrorDepth(1, fmt.Sprintf(format, args...))
}
