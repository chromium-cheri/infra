// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/satlab/internal/parse"
)

const (
	// ShivasPath is the path to the shivas tool.
	shivasPath = "/usr/local/bin/shivas"

	// GetHostIdentifierPath is the path to the get_host_identifier script.
	getHostIdentifierPath = "/usr/local/bin/get_host_identifier"

	// DockerPath is the path to the wrapper around docker.
	dockerPath = "/usr/local/bin/docker"

	// Separator is the separator between the prefix and main part of the host.
	separator = "-"
)

type Decision int

const (
	Unknown Decision = iota
	Keep
	Reject
	// Modify is used only by replacing things.
	Modify
)

// ShivasParams contains a list of arguments to the shivas command, as well as
// a description of how to process those arguments.
//
// TODO(gregorynisbet): Make ShivasParams less complicated. Add some methods that
// take parameter lists and transform them in predictable ways instead of having
// fields that insert or modify values.
//
type ShivasParams struct {
	// ServiceAccountJson is the account to the credential to use for shivas.
	ServiceAccountJson string
	// Command is the parsed command line with positional arguments, nullary flags,
	// and unary flags.
	Command *parse.CommandParseResult
	// DefaultDecision is the policy for unrecognized flags.
	// Valid values for DefaultDecision are Keep and Reject.
	DefaultDecision Decision
	// RetainFlag is a map that overrides the default decision for various flags.
	// For example, the "shivas add dut" command does not accept model or board fields.
	// This can be expressed by rejecting these flags.
	//
	// {
	//   "model": reject,
	//   "board": reject,
	// }
	RetainFlag map[string]Decision
	// PrefixFlags shows which flags need to have a prefix
	// appended to them (with the separator "-").
	PrefixFlags map[string]string
	// Which positions among the positional arguments to prefix.
	PrefixPositionalArgs map[int]string
	// InsertedFlags inserts additional flags into a call of the thing.
	InsertedFlags map[string]string
}

// GetFlagDecision takes a flag, a retention map and the default decision and determines
// what to do with a given command line flag.
func getFlagDecision(
	flag string,
	defaultDecision Decision,
	retainFlag map[string]Decision,
) Decision {
	decision, ok := retainFlag[flag]
	if !ok {
		return defaultDecision
	}
	return decision
}

// CreateShivasCommand builds a shivas command line.
func CreateShivasCommand(p *ShivasParams) ([]string, error) {
	if p == nil {
		return nil, errors.New("argument to CreateShivasCommand cannot be nil")
	}
	if p.Command == nil {
		return nil, errors.New("command cannot be nil")
	}
	var out []string
	out = append(out, shivasPath)
	for _, item := range p.Command.Commands {
		out = append(out, item)
	}
	if p.ServiceAccountJson != "" {
		out = append(out, "-service-account-json")
		out = append(out, p.ServiceAccountJson)
	}

	// Add inserted flags.
	flags := make(map[string]string)
	for key, val := range p.Command.Flags {
		flags[key] = val
	}
	for key, val := range p.InsertedFlags {
		flags[key] = val
	}

	// Add inserted flags to the retain flag map
	// as well.
	retainFlag := make(map[string]Decision)
	for key, val := range p.RetainFlag {
		retainFlag[key] = val
	}
	for key := range p.InsertedFlags {
		retainFlag[key] = Keep
	}

	// Ensure that the output of CreateShivasCommand is deterministic.
	// We sort over the keys in lexicographic order.
	{
		var keys []string
		for key := range p.Command.NullaryFlags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			val := p.Command.NullaryFlags[key]
			if !val {
				continue
			}
			decision := getFlagDecision(key, p.DefaultDecision, p.RetainFlag)
			if decision != Reject {
				out = append(out, fmt.Sprintf("-%s", key))
			}
		}
	}
	// Same as above. We must sort the keys first in order to ensure that the output of
	// CreateShivasCommand is deterministic.
	{
		var keys []string
		for key := range flags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			val := flags[key]
			decision := getFlagDecision(key, p.DefaultDecision, retainFlag)
			if decision != Reject {
				out = append(out, fmt.Sprintf("-%s", key))
				// Decorate the value if the key is one of the chosen keys
				// whose value takes a prefix (for example, -name).
				if prefix := p.PrefixFlags[strings.TrimPrefix(key, "-")]; prefix != "" {
					val = fmt.Sprintf("%s%s%s", prefix, separator, val)
				}
				out = append(out, val)
			}
		}
	}
	for pos, item := range p.Command.PositionalArgs {
		if prefix := p.PrefixPositionalArgs[pos]; prefix != "" {
			item = fmt.Sprintf("%s%s%s", prefix, separator, item)
		}
		out = append(out, item)
	}
	return out, nil
}

// GetHostIdentifier gets the host identifier value.
func GetDockerHostBoxIdentifier() (string, error) {
	out, err := exec.Command(getHostIdentifierPath).Output()
	if err != nil {
		return "", errors.Annotate(err, "get host identifier").Err()
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}

// GetServiceAccountContent gets the content of the service account.
func GetServiceAccountContent() (string, error) {
	out, err := exec.Command(
		dockerPath,
		"exec",
		"drone",
		"/bin/cat",
		"/creds/service_accounts/skylab-drone.json",
	).Output()
	if err != nil {
		return "", errors.Annotate(err, "get service account content").Err()
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}
