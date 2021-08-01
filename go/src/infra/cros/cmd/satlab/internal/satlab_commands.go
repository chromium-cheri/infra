// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package satlab

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os/exec"
	"sort"
	"strings"
)

// ShivasPath is the path to the shivas tool.
const shivasPath = "/usr/local/bin/shivas"

// GetHostIdentifierPath is the path to the get_host_identifier script.
const getHostIdentifierPath = "/usr/local/bin/get_host_identifier"

// DockerPath is the path to the wrapper around docker.
const dockerPath = "/usr/local/bin/docker"

// Separator is the separator between the prefix and main part of the host.
const separator = "-"

// ShivasParams contains a list of arguments to the shivas command, as well as
// a description of how to process those arguments.
type ShivasParams struct {
	// ServiceAccountJson is the account to the credential to use for shivas.
	ServiceAccountJson string
	// Command is the parsed command line with positional arguments, nullary flags,
	// and unary flags.
	Command *CommandParseResult
	// DefaultDecision is the policy for unrecognized flags.
	DefaultDecision int
	// RetainFlag is a map that overrides the default decision for various flags.
	// For example, the "shivas add dut" command does not accept model or board fields.
	// This can be expressed by rejecting these flags.
	//
	// {
	//   "model": reject,
	//   "board": reject,
	// }
	RetainFlag map[string]int
	// PrefixFlags shows which flags need to have a prefix
	// appended to them (with the separator "-").
	PrefixFlags map[string]string
	// Which positions among the positional arguments to prefix.
	PrefixPositionalArgs map[int]string
	// InsertedFlags inserts additional flags into a call of the thing.
	InsertedFlags map[string]string
}

const (
	unknown = iota
	keep    = iota
	reject  = iota
	// Modify is used only by replacing things.
	modify = iota
)

// GetFlagDecision takes a flag, a retention map and the default decision and determines
// what to do with a given command line flag.
func getFlagDecision(
	flag string,
	defaultDecision int,
	retainFlag map[string]int,
) int {
	decision, ok := retainFlag[flag]
	if !ok {
		return defaultDecision
	}
	return decision
}

// MakeShivasCommand builds a shivas command line.
func MakeShivasCommand(p *ShivasParams) ([]string, error) {
	if p == nil {
		return nil, errors.New("argument to MakeShivasCommand cannot be nil")
	}
	if p.Command == nil {
		return nil, errors.New("command cannot be nil")
	}
	var out []string
	out = append(out, shivasPath)
	for _, item := range p.Command.Command {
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
	retainFlag := make(map[string]int)
	for key, val := range p.RetainFlag {
		retainFlag[key] = val
	}
	for key := range p.InsertedFlags {
		retainFlag[key] = keep
	}

	// Ensure that the output of MakeShivasCommand is deterministic.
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
			if decision != reject {
				out = append(out, fmt.Sprintf("-%s", key))
			}
		}
	}
	// Same as above. We must sort the keys first in order to ensure that the output of
	// MakeShivasCommand is deterministic.
	{
		var keys []string
		for key := range flags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			val := flags[key]
			decision := getFlagDecision(key, p.DefaultDecision, retainFlag)
			if decision != reject {
				out = append(out, fmt.Sprintf("-%s", key))
				// Decorate the value if the key is one of the chosen keys
				// whose value takes a prefix (for example, -name).
				if prefix := p.PrefixFlags[stripFlagPrefix(key)]; prefix != "" {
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
func getHostIdentifier() (string, error) {
	out, err := exec.Command(getHostIdentifierPath).Output()
	if err != nil {
		return "", fmt.Errorf("getHostIdentifier: %s", err)
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}

// GetServiceAccountContent gets the content of the service account.
func getServiceAccountContent() (string, error) {
	out, err := exec.Command(
		dockerPath,
		"exec",
		"drone",
		"/bin/cat",
		"/creds/service_accounts/skylab-drone.json",
	).Output()
	if err != nil {
		return "", fmt.Errorf("getServiceAccountContent: %s", err)
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}

// MakeTempFile makes a temporary file.
func makeTempFile(content string) (string, error) {
	f, err := ioutil.TempFile("", "")
	if err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	if err := ioutil.WriteFile(name, []byte(content), 0o077); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	return name, nil
}
