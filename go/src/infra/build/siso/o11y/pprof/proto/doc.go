// Package proto provides protocol buffer message for profiler.
//
// It is copied from
// https://github.com/google/pprof/tree/1710fef4ab10e4adc3c93771e7e0d9a1e174118b/proto
// and it generates go package from the proto definition.
package proto

//go:generate ../../../scripts/gen_protoc-gen-go
//go:generate protoc -I. --go_out=. --go_opt=paths=source_relative profile.proto
