package cmd

import "github.com/maruel/subcommands"

type RtsFlags struct {
	subcommands.CommandRunBase

	progressSinkPort int
	tlsCommonPort    int
}

func (r *RtsFlags) InitFlags() {
	r.Flags.IntVar(&r.progressSinkPort, "progress-sink-port", 0, "Port for the local ProgressSink gRPC server. The default value implies a random port selection.")
	r.Flags.IntVar(&r.tlsCommonPort, "tls-common-port", 0, "Port for the local TLSCommon gRPC server. The default value implies a random port selection.")
}
