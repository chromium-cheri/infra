// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dns

import (
	"fmt"
	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/paths"
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/errors"
)

// A classifier takes a line and determines whether to keep, remove, or modify it.
type classifier func(string) commands.Decision

// A replacer takes a line that is selected to be modified and modifies it.
type replacer func(string) string

// GetDNSFileContent gets the content of a DNS file.
func getDNSFileContent() (string, error) {
	args := []string{
		paths.DockerPath,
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
	name, err := commands.MakeTempFile(content)
	if err != nil {
		return errors.Annotate(err, "set backup dns file content").Err()
	}
	args := []string{
		paths.DockerPath,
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
	name, err := commands.MakeTempFile(content)
	if err != nil {
		return errors.Annotate(err, "set dns file content").Err()
	}
	args := []string{
		paths.DockerPath,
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
		paths.DockerPath,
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

	classifier := func(line string) commands.Decision {
		words := strings.Fields(line)
		// Keep blank lines.
		if len(words) == 0 {
			return commands.Keep
		}
		// Keep comments.
		if strings.HasPrefix(nth(words, 0), "#") {
			return commands.Keep
		}
		// Modify lines of the form: addr host.
		// Discard lines of this form after the first one has been
		// processed.
		if _, ok := hostToAddr[nth(words, 1)]; ok {
			host := nth(words, 1)
			if _, alreadySeen := seen[host]; !alreadySeen {
				seen[host] = true
				return commands.Modify
			}
			return commands.Reject
		}
		return commands.Keep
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
		case commands.Unknown:
			return nil, errors.New("unexpected decision")
		case commands.Keep:
			out = append(out, line)
		case commands.Modify:
			out = append(out, replacer(line))
		case commands.Reject:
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
