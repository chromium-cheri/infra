// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testplan

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"go.chromium.org/infra/cros/satlab/common/site"
)

const (
	includeFilter             = "compatibility:include-filter"
	AndroidBuildInternalScope = "https://www.googleapis.com/auth/androidbuild.internal"
	CloudPlatformScope        = "https://www.googleapis.com/auth/cloud-platform"
	AndroidBuildApi           = "https://androidbuildinternal.googleapis.com/android/internal/build/v3"
	DtsTradefedJar            = "dts-tradefed.jar"
	AndroidDtsZip             = "android-dts.zip"
	TestPrefix                = "tradefed.dts."
)

// type testplanBase struct {
// 	subcommands.CommandRunBase
// }

var TestplanCmd = &subcommands.Command{
	UsageLine: "get [key]",
	ShortDesc: "get user settings",
	CommandRun: func() subcommands.CommandRun {
		c := &getTestplan{}
		c.Flags.Var(&c.TestPlans, "plan", "test plan name")
		c.Flags.IntVar(&c.Build, "build", 0, "build ID")
		c.Flags.StringVar(&c.Target, "ts", "test_suites_x86_64-trunk_staging", "test suites")
		c.Flags.BoolVar(&c.TF, "tf", false, "Show tradefed invocation (include-filter)")

		return c
	},
}

type getTestplan struct {
	subcommands.CommandRunBase

	TestPlans stringSlice
	Build     int
	Target    string
	TF        bool
}

func (c *getTestplan) Run(a subcommands.Application, _ []string, _ subcommands.Env) int {
	if err := c.innerRun(); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

type stringSlice []string

func (s *stringSlice) String() string {
	return fmt.Sprintf("%v", *s)
}

func (s *stringSlice) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func getAuthorizedHTTP(timeout time.Duration) (*http.Client, error) {
	serviceAccountJSONPath := site.GetServiceAccountPath()
	jsonData, err := os.ReadFile(serviceAccountJSONPath)
	check(err)
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, AndroidBuildInternalScope)
	check(err)
	client := &http.Client{
		Timeout: timeout,
		Transport: &oauth2.Transport{
			Source: creds.TokenSource,
			Base:   &http.Transport{},
		},
	}
	return client, err
}

func (c *getTestplan) downloadArtifact(dest *os.File) {
	client, err := getAuthorizedHTTP(1000 * time.Second)
	check(err)

	url := fmt.Sprintf("/builds/%d/%s/attempts/latest/artifacts/%s/url", c.Build, c.Target, AndroidDtsZip)
	req, err := http.NewRequestWithContext(context.Background(), "GET", AndroidBuildApi+url, nil)
	check(err)
	resp, err := client.Do(req)
	if resp.StatusCode != 200 {
		err = fmt.Errorf("Cannot fetch %s", url)
	}
	check(err)
	defer resp.Body.Close()

	check(err)

	totalBytes := resp.ContentLength
	var downloadedBytes int64 = 0

	buffer := make([]byte, 64*1024)
	for {
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			_, writeErr := dest.Write(buffer[:n])
			if writeErr != nil {
				log.Fatal(writeErr)
			}
			downloadedBytes += int64(n)
			fmt.Printf("\rDownloading %s... %d%% complete", AndroidDtsZip, 100*downloadedBytes/totalBytes)
		}
		if err == io.EOF {
			fmt.Println()
			break
		}
		check(err)
	}

	_, err = io.Copy(dest, resp.Body)
	check(err)

}

func extractTradefedJar(tmpFile *os.File, tmpDir string) string {
	log.Printf("Extracting %s...\n", DtsTradefedJar)

	err := unzip(tmpFile.Name(), tmpDir)
	check(err)
	tmpTfDir, err := os.MkdirTemp(tmpDir, "dts-tradefed")
	check(err)
	err = unzip(fmt.Sprintf("%s/android-dts/tools/%s", tmpDir, DtsTradefedJar), tmpTfDir)
	check(err)
	tmpFile.Close()
	return tmpTfDir
}

func (c *getTestplan) checkArgs() error {
	var err error

	if len(c.TestPlans) == 0 {
		err = errors.New("No Test Plans provided")
	}
	if c.Build == 0 {
		err = errors.New("No Build ID provided")
	}
	return err

}

func (c *getTestplan) innerRun() error {
	defer os.Exit(0)

	err := c.checkArgs()
	check(err)

	tmpFile, err := os.CreateTemp("", "tmp.zip")
	check(err)
	defer os.Remove(tmpFile.Name())

	c.downloadArtifact(tmpFile)
	tmpDir, err := os.MkdirTemp(os.TempDir(), "tradefed")
	check(err)
	defer os.RemoveAll(tmpDir)
	tmpTfDir := extractTradefedJar(tmpFile, tmpDir)

	for _, tp := range c.TestPlans {
		fmt.Printf("\nTest Plan: %s\n", tp)
		cfg := openXml(tmpTfDir+"/config/", tp+".xml")

		testModules := slices.Collect(maps.Keys(getTestModules(cfg)))
		log.Printf("Found %d Test Modules", len(testModules))

		var prefixedTestModules []string
		for _, tm := range testModules {
			if c.TF {
				fmt.Printf("--include-filter %s ", tm)
			}
			prefixedTestModules = append(prefixedTestModules, TestPrefix+tm)
		}
		fmt.Printf("\n-test-name-includes %s\n", strings.Join(prefixedTestModules, ","))
	}
	return nil
}

func check(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		runtime.Goexit()
	}
}

func unzip(filename string, dest string) error {
	reader, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("failed to create zip reader: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		filePath := filepath.Join(dest, file.Name)

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(filePath, os.ModePerm); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
			return fmt.Errorf("failed to create directory for file: %w", err)
		}
		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}

		srcFile, err := file.Open()
		if err != nil {
			dstFile.Close()
			return fmt.Errorf("failed to open zip file: %w", err)
		}
		_, err = io.Copy(dstFile, srcFile)

		dstFile.Close()
		srcFile.Close()
		if err != nil {
			return fmt.Errorf("failed to copy file contents: %w", err)
		}
	}

	return nil
}

func getTestModules(cfg Configuration) TestModules {
	testModules := make(TestModules)
	for i := range cfg.Options {
		if strings.Compare(cfg.Options[i].Name, includeFilter) == 0 {
			testModules[strings.Fields(cfg.Options[i].Value)[0]] = true
		}
	}

	for i := range cfg.Includes {
		maps.Copy(testModules, getTestModules(cfg.Includes[i].Configuration))
	}
	return testModules
}

func openXml(dir string, xmlName string) Configuration {

	xmlFile, err := os.Open(dir + xmlName)
	if err != nil {
		log.Fatal(err)
	}

	// log.Println("Reading " + dir + xmlName)
	defer xmlFile.Close()
	data, _ := io.ReadAll(xmlFile)

	var cfg Configuration

	xml.Unmarshal(data, &cfg)

	for i := range cfg.Includes {
		xml := fmt.Sprintf("%s.xml", cfg.Includes[i].Name)
		cfg.Includes[i].Configuration = openXml(dir, xml)
	}

	return cfg
}

type TestModules map[string]bool

type Configuration struct {
	XMLName     xml.Name  `xml:"configuration"`
	Description string    `xml:"description,attr"`
	Includes    []Include `xml:"include"`
	Options     []Option  `xml:"option"`
}

type Include struct {
	XMLName       xml.Name `xml:"include"`
	Name          string   `xml:"name,attr"`
	Configuration Configuration
}

type Option struct {
	XMLName xml.Name `xml:"option"`
	Name    string   `xml:"name,attr"`
	Value   string   `xml:"value,attr"`
}
