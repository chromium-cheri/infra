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
// TODO: Refactor this so that there's a simpler interface to create a shivas command.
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
	return strings.TrimRight(string(out), "\n\t"), nil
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

// GetDNSFileContent gets the content of a DNS file.
func getDNSFileContent() (string, error) {
	args := []string{
		dockerPath,
		"exec",
		"dns",
		"/bin/cat",
		"/etc/dut_hosts/hosts",
	}
	out, err := exec.Command(args[0], args[1:]...).Output()
	if err != nil {
		return "", errors.Annotate(err, "get dns file content").Err()
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}

// SetBackupDNSFileContent set the content of the backup DNS file.
func setBackupDNSFileContent(content string) error {
	name, err := MakeTempFile(content)
	if err != nil {
		return errors.Annotate(err, "set backup dns file content").Err()
	}
	args := []string{
		dockerPath,
		"cp",
		name,
		"dns:/etc/dut_hosts/hosts.BAK",
	}
	err = exec.Command(args[0], args[1:]...).Run()
	if err != nil {
		return errors.Annotate(
			err,
			fmt.Sprintf(
				"set backup dns file content: running %s",
				strings.Join(args, " "),
			),
		).Err()
	}
	return nil
}

// SetBackupDNSFileContent set the content of the DNS file.
func setDNSFileContent(content string) error {
	name, err := MakeTempFile(content)
	if err != nil {
		return errors.Annotate(err, "set dns file content").Err()
	}
	args := []string{
		dockerPath,
		"cp",
		name,
		"dns:/etc/dut_hosts/hosts.BAK",
	}
	err = exec.Command(args[0], args[1:]...).Run()
	if err != nil {
		return errors.Annotate(
			err,
			fmt.Sprintf(
				"set dns file content: running %s",
				strings.Join(args, " "),
			),
		).Err()
	}
	return nil
}

// HupDNSProcess sends the hangup signal to the dnsmasq process inside the dns container
// and forces it to reloads its config.
func hupDNSProcess() error {
	args := []string{
		dockerPath,
		"exec",
		"dns",
		"/bin/sh",
		"-c",
		"/usr/bin/killall -HUP dnsmasq",
	}
	err := exec.Command(args[0], args[1:]...).Run()
	if err != nil {
		return errors.Annotate(err, "hup dns process").Err()
	}
	return nil
}

// EnsureDNSRecords ensures that the given DNS records in question are up to date with respect to
// a map mapping hostnames to addresses.
func ensureDNSRecords(hostToAddr map[string]string) error {
	content, err := getDNSFileContent()
	if err != nil {
		return errors.Annotate(err, "ensure dns records").Err()
	}
	// Set the backup DNS file so that the user can see the previous state.
	if err := setBackupDNSFileContent(content); err != nil {
		return errors.Annotate(err, "ensure dns records").Err()
	}
	newContent, err := makeNewDNSContent(strings.Split(content, "\n"), hostToAddr)
	if err != nil {
		return errors.Annotate(err, "ensure dns records").Err()
	}
	if err := setDNSFileContent(strings.Join(newContent, "\n")); err != nil {
		return errors.Annotate(err, "ensure dns records").Err()
	}
	if err := hupDNSProcess(); err != nil {
		return errors.Annotate(err, "ensure dns records").Err()
	}
	return nil
}

// MakeClassifier makes a classifier that determines whether to modify a given addr, host line or not.
// MakeClassifier modifies its argument seen.
func MakeClassifier(seen map[string]bool, hostToAddr map[string]string) classifier {

	nth := func(els []string, idx int) string {
		if idx >= len(els) {
			return ""
		}
		return els[idx]
	}

	classifier := func(line string) Decision {
		words := strings.Fields(line)
		// Keep blank lines.
		if len(words) == 0 {
			return Keep
		}
		// Keep comments.
		if strings.HasPrefix(nth(words, 0), "#") {
			return Keep
		}
		// Modify lines of the form: addr host.
		// Discard lines of this form after the first one has been
		// processed.
		if _, ok := hostToAddr[nth(words, 1)]; ok {
			host := nth(words, 1)
			if _, alreadySeen := seen[host]; !alreadySeen {
				seen[host] = true
				return Modify
			}
			return Reject
		}
		return Keep
	}
	return classifier
}

// MakeReplacer takes a map from hostnames to addresses and constructs a new line containing "addr host".
func MakeReplacer(hostToAddr map[string]string) replacer {

	nth := func(els []string, idx int) string {
		if idx >= len(els) {
			return ""
		}
		return els[idx]
	}

	replacer := func(line string) string {
		words := strings.Fields(line)
		return fmt.Sprintf("%s\t%s", hostToAddr[nth(words, 1)], nth(words, 1))
	}
	return replacer
}

// MakeNewDNSContent takes the old content and a map from hostnames to addresses and ensure that the
// new content is consistent with the map.
func makeNewDNSContent(lines []string, hostToAddr map[string]string) ([]string, error) {
	seen := make(map[string]bool)

	classifier := MakeClassifier(seen, hostToAddr)

	replacer := MakeReplacer(hostToAddr)

	return replaceLineContents(
		lines,
		classifier,
		replacer,
	)
}

// ReplaceLineContents walks a sequence of lines and keeps, modifies, or removes each line
// according to the classifier and replacer.
func replaceLineContents(lines []string, classifier classifier, replacer replacer) ([]string, error) {
	var out []string
	for _, line := range lines {
		decision := classifier(line)
		switch decision {
		case Unknown:
			return nil, errors.New("unexpected decision")
		case Keep:
			out = append(out, line)
		case Modify:
			out = append(out, replacer(line))
		case Reject:
			continue
		default:
			return nil, errors.New("unrecongized decision")
		}
	}
	return out, nil
}

// UpdateSingleDNSRecord ensures that the contents of the /etc/hosts file in the dns container are up to date
// with a given host and address.
func UpdateSingleDNSRecord(host string, addr string) error {
	if host == "" {
		return errors.New("no hostname")
	}
	if addr == "" {
		return errors.New("no address")
	}
	return ensureDNSRecords(map[string]string{
		host: addr,
	})
}
