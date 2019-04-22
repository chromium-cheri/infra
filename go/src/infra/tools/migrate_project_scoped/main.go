// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"github.com/golang/protobuf/proto"
	"io/ioutil"
	"net/url"
	"os"
	"path"
	"strings"

	logdogpb "go.chromium.org/luci/logdog/api/config/svcconfig"
	schedulerpb "go.chromium.org/luci/scheduler/appengine/messages"
)

var projectPath = flag.String(
	"path",
	"",
	"path to the folder containing the LUCI project specific configurations")

var scopedIdentity = flag.String(
	"serviceaccount",
	"",
	"project scoped service account email",
)

// reporterFunc specifies an function to generate a report
type reporterFunc func(path string, identity string) ([]RequiredChange, error)

// RequiredChange resembles an ACL change required to perform a LUCI project
// migration to a use a LUCI project scoped service accounts.
type RequiredChange struct {
	Type    string
	Target  string
	Comment string
	Fix     string
}

// Reporter resembles the data structure of a per-service reporting functionality.
type Reporter struct {
	ServiceName string
	ConfigName  string
	Run         reporterFunc
}

func genReportForLogDog(path string, identity string) (changes []RequiredChange, err error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return
	}

	config := logdogpb.ProjectConfig{}
	err = proto.UnmarshalText(string(content), &config)
	if err != nil {
		return
	}

	change := RequiredChange{
		Type:    "GCS Bucket ACL",
		Target:  config.ArchiveGsBucket,
		Comment: "Grant project scoped service account the permissions {read,write}",
		Fix:     fmt.Sprintf("gsutil acl ch -u %s:WRITE gs://%s", identity, config.ArchiveGsBucket)}
	changes = append(changes, change)

	return
}

func genReportForScheduler(path string, identity string) (changes []RequiredChange, err error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return
	}

	config := schedulerpb.ProjectConfig{}
	err = proto.UnmarshalText(string(content), &config)
	if err != nil {
		return
	}

	for _, trigger := range config.Trigger {
		giturl, err := url.Parse(trigger.Gitiles.Repo)
		if err != nil {
			return changes, err
		}
		hostparts := strings.Split(giturl.Host, ".")
		if len(hostparts) <= 0 {
			err := fmt.Errorf("Expected non-empty host name in %s", giturl.Host)
			return changes, err
		}
		change := RequiredChange{
			Type:    "Gitiles ACL",
			Target:  trigger.Gitiles.Repo,
			Comment: "Grant project scoped service account the permissions {read,write}",
			Fix:     fmt.Sprintf("gob-ctl acl %s --reader email/%s", hostparts[0], identity),
		}
		changes = append(changes, change)
	}

	return
}

var (
	definedReporters = []Reporter{
		{
			ServiceName: "LogDog",
			ConfigName:  "luci-logdog.cfg",
			Run:         genReportForLogDog,
		},
		{
			ServiceName: "Scheduler",
			ConfigName:  "luci-scheduler.cfg",
			Run:         genReportForScheduler,
		},
	}
)

func run() error {
	flag.Parse()
	if len(flag.Args()) > 0 {
		return fmt.Errorf("unexpected args: %q", flag.Args())
	}

	for _, reporter := range definedReporters {
		configPath := path.Join(*projectPath, reporter.ConfigName)
		requiredChanges, err := reporter.Run(configPath, *scopedIdentity)
		if err != nil {
			return fmt.Errorf("Error while analyzing %s config: %v", reporter.ServiceName, err)
		}
		fmt.Printf("Migration of Service: %s\n", reporter.ServiceName)
		for _, change := range requiredChanges {
			fmt.Printf("Type: %s, Target: %s, Comment: %s\n", change.Type, change.Target, change.Comment)
			fmt.Printf("  Suggested fix: %s\n", change.Fix)
		}
		fmt.Println("-----------------------------------------")
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
