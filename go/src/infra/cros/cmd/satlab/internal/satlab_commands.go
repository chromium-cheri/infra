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
		return "", fmt.Errorf("getDNSFileContent: %s", err)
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

// SetBackupDNSFileContent set the content of the backup DNS file.
func setBackupDNSFileContent(content string) error {
	name, err := makeTempFile(content)
	if err != nil {
		return fmt.Errorf("setBackupDNSFileContent: %s", err)
	}
	args := []string{
		dockerPath,
		"cp",
		name,
		"dns:/etc/dut_hosts/hosts.BAK",
	}
	err = exec.Command(args[0], args[1:]...).Run()
	if err != nil {
		return fmt.Errorf("setBackupDNSFileContent: running %s: %s", strings.Join(args, " "), err)
	}
	return nil
}

// SetBackupDNSFileContent set the content of the DNS file.
func setDNSFileContent(content string) error {
	name, err := makeTempFile(content)
	if err != nil {
		return fmt.Errorf("setDNSFileContent: %s", err)
	}
	args := []string{
		dockerPath,
		"cp",
		name,
		"dns:/etc/dut_hosts/hosts.BAK",
	}
	err = exec.Command(args[0], args[1:]...).Run()
	if err != nil {
		return fmt.Errorf("setDNSFileContent: running %s: %s", strings.Join(args, " "), err)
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
		return fmt.Errorf("hupDNSProcess: %s", err)
	}
	return nil
}

// EnsureDNSRecords ensures that the given DNS records in question are up to date with respect to
// a map mapping hostnames to addresses.
func ensureDNSRecords(hostToAddr map[string]string) error {
	content, err := getDNSFileContent()
	if err != nil {
		return fmt.Errorf("ensureDNSRecords: %s", err)
	}
	if err := setBackupDNSFileContent(content); err != nil {
		return fmt.Errorf("ensureDNSRecords: %s", err)
	}
	newContent, err := makeNewDNSContent(strings.Split(content, "\n"), hostToAddr)
	if err != nil {
		return fmt.Errorf("ensureDNSRecords: %s", err)
	}
	if err := setDNSFileContent(strings.Join(newContent, "\n")); err != nil {
		return fmt.Errorf("ensureDNSRecords: %s", err)
	}
	err = hupDNSProcess()
	if err != nil {
		return fmt.Errorf("ensureDNSRecords: %s", err)
	}
	return nil
}

// MakeClassifier makes a classifier that determines whether to modify a given addr, host line or not.
// MakeClassifier modifies its argument seen.
func makeClassifier(seen map[string]bool, hostToAddr map[string]string) classifier {

	nth := func(els []string, idx int) string {
		if idx >= len(els) {
			return ""
		}
		return els[idx]
	}

	classifier := func(line string) int {
		words := strings.Fields(line)
		// Keep blank lines.
		if len(words) == 0 {
			return keep
		}
		// Keep comments.
		if strings.HasPrefix(nth(words, 0), "#") {
			return keep
		}
		// Modify lines of the form: addr host.
		// Discard lines of this form after the first one has been
		// processed.
		if _, ok := hostToAddr[nth(words, 1)]; ok {
			host := nth(words, 1)
			if _, alreadySeen := seen[host]; !alreadySeen {
				seen[host] = true
				return modify
			}
			return reject
		}
		return keep
	}
	return classifier
}

// MakeReplacer takes a map from hostnames to addresses and constructs a new line containing "addr host".
func makeReplacer(hostToAddr map[string]string) replacer {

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

	classifier := makeClassifier(seen, hostToAddr)

	replacer := makeReplacer(hostToAddr)

	return replaceLineContents(
		lines,
		classifier,
		replacer,
	)
}

// UpdateSingleDNSRecord ensures that the contents of the /etc/hosts file in the dns container are up to date
// with a given host and address.
func updateSingleDNSRecord(host string, addr string) error {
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
