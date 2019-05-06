// Copyright 2019 The Chromium Authors. All rights reserved.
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

// reporterFunc specifies a function to generate a report.
type reporterFunc func(path string, identity string) ([]requiredChange, error)

// requiredChange resembles an ACL change required to perform a LUCI project
// migration to use a LUCI project scoped service account.
type requiredChange struct {
	changeType string
	target     string
	comment    string
	fix        string
}

// reporter resembles the data structure of a per-service reporting functionality.
type reporter struct {
	serviceName string
	configName  string
	run         reporterFunc
}

func genReportForLogDog(path string, identity string) (changes []requiredChange, err error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return
	}

	config := logdogpb.ProjectConfig{}
	err = proto.UnmarshalText(string(content), &config)
	if err != nil {
		return
	}

	change := requiredChange{
		changeType: "GCS Bucket ACL",
		target:     config.ArchiveGsBucket,
		comment:    "Grant project scoped service account the permissions {read,write}",
		fix:        fmt.Sprintf("gsutil acl ch -u %s:WRITE gs://%s", identity, config.ArchiveGsBucket)}

	changes = append(changes, change)

	return
}

func genReportForScheduler(path string, identity string) (changes []requiredChange, err error) {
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
		change := requiredChange{
			changeType: "Gitiles ACL",
			target:     trigger.Gitiles.Repo,
			comment:    "Grant project scoped service account the read permissions",
			fix:        fmt.Sprintf("gob-ctl acl %s --reader email/%s", hostparts[0], identity),
		}
		changes = append(changes, change)
	}

	return
}

var (
	definedreporters = []reporter{
		{
			serviceName: "LogDog",
			configName:  "luci-logdog.cfg",
			run:         genReportForLogDog,
		},
		{
			serviceName: "Scheduler",
			configName:  "luci-scheduler.cfg",
			run:         genReportForScheduler,
		},
	}
)

func run() error {
	flag.Parse()
	if len(flag.Args()) > 0 {
		return fmt.Errorf("unexpected args: %q", flag.Args())
	}

	for _, reporter := range definedreporters {
		configPath := path.Join(*projectPath, reporter.configName)
		requiredChanges, err := reporter.run(configPath, *scopedIdentity)
		if err != nil {
			return fmt.Errorf("Error while analyzing %s config: %v", reporter.serviceName, err)
		}
		fmt.Printf("Migration of Service: %s\n", reporter.serviceName)
		for _, change := range requiredChanges {
			fmt.Printf("Type: %s, Target: %s, Comment: %s\n", change.changeType, change.target, change.comment)
			fmt.Printf("  Suggested fix:\n\t%s\n", change.fix)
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
