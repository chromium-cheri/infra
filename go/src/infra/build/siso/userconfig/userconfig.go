// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package userconfig provides per-user config, stored in user config dir.
package userconfig

// TODO(ukai): add subcommand to manage user config like `git config`.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/golang/glog"

	"infra/build/siso/auth/cred"
)

type userConfig map[string]map[string]string

var userValue = sync.OnceValue(func() userConfig {
	cdir, err := os.UserConfigDir()
	if err != nil {
		glog.Errorf("failed to detect user config dir: %v", err)
		return userConfig{}
	}
	fname := filepath.Join(cdir, "siso", "config")
	buf, err := os.ReadFile(fname)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			glog.Infof("failed to read %q: %v", fname, err)
		} else {
			glog.Errorf("failed to read %q: %v", fname, err)
		}
		return userConfig{}
	}
	var v userConfig
	err = unmarshal(buf, &v)
	if err != nil {
		glog.Errorf("failed to unmarshal %q: %v", fname, err)
		return userConfig{}
	}
	glog.Infof("load userconfig from %q: %#v", fname, v)
	return v
})

var knownKeys = map[string][]string{
	"auth":  {"credential_helper"},
	"core":  {"project"},
	"reapi": {"instance", "address"},
	"o11y":  {"verbose_failures", "enable_cloud_logging", "enable_cloud_profiler", "enable_cloud_trace", "enable_resultstore"},
}

func unmarshal(buf []byte, c *userConfig) error {
	if *c == nil {
		*c = map[string]map[string]string{}
	}
	lines := strings.Split(string(buf), "\n")
	var category string
	for lineno, line := range lines {
		i := strings.IndexByte(line, '#')
		if i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			category = line[1 : len(line)-1]
			if _, found := (*c)[category]; found {
				return fmt.Errorf("duplicate category %q at line %d", category, lineno+1)
			}
			(*c)[category] = map[string]string{}
			continue
		}
		switch category {
		case "auth", "core", "reapi", "o11y":
		default:
			return fmt.Errorf("unknown category %q for %q at line %d", category, line, lineno+1)
		}
		k, v, found := strings.Cut(line, "=")
		if !found {
			return fmt.Errorf("invalid line %q at line %d", line, lineno+1)
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if !slices.Contains(knownKeys[category], k) {
			return fmt.Errorf("unknown key %q in category %q at line %d", k, category, lineno+1)
		}
		(*c)[category][k] = v
	}
	return nil
}

// CredentialHelper returns a path of default credential helper.
// Environment variable SISO_CREDENTIAL_HELPER will supercede
// values in user config file.
func CredentialHelper() string {
	v := userValue()
	helper := v["auth"]["credential_helper"]
	if helper == "" {
		helper = cred.DefaultCredentialHelper()
	}
	if e, ok := os.LookupEnv("SISO_CREDENTIAL_HELPER"); ok {
		helper = e
	}
	return helper
}

// ProjectID returns a cloud project ID to use.
// Environment variable SISO_PROJECT will supercede
// values in user config file.
func ProjectID() string {
	v := userValue()
	projectID := v["core"]["project"]
	if e, ok := os.LookupEnv("SISO_PROJECT"); ok {
		projectID = e
	}
	return projectID
}

// REAPI returns a reapi option to use.
// It includes
//   - instance
//   - address
//
// Environment variable SISO_REAPI_INSTANCE and SISO_REAPI_ADDRESS will
// supercede values in user config file.
func REAPI() map[string]string {
	v := userValue()["reapi"]
	if v == nil {
		v = map[string]string{}
	}
	if e, ok := os.LookupEnv("SISO_REAPI_INSTANCE"); ok {
		v["instance"] = e
	}
	if e, ok := os.LookupEnv("SISO_REAPI_ADDRESS"); ok {
		v["address"] = e
	}
	return v
}

// O11y returns an observerability options to use.
// It includes
//   - verbose_failrues
//   - enable_cloud_logging
//   - enable_cloud_profiler
//   - enable_cloud_trace
//   - enable_resultstore
//
// verbose_failure=true if not found in config file.
func O11y() map[string]string {
	v := userValue()["o11y"]
	if v == nil {
		v = map[string]string{}
	}
	if _, found := v["verbose_failures"]; !found {
		v["verbose_failures"] = "true"
	}
	return v
}
