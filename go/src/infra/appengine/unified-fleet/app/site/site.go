// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package site

import (
	"fmt"
	"os"
	"path/filepath"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/server"
)

var defaultPort = "8082"
var adminPort = "7999"

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults.
var DefaultAuthOptions = chromeinfra.SetDefaultAuthOptions(auth.Options{
	SecretsDir: SecretsDir(),
})

// SecretsDir customizes the location for auth-related secrets.
func SecretsDir() string {
	configDir := os.Getenv("XDG_CACHE_HOME")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".cache")
	}
	return filepath.Join(configDir, "ufs", "auth")
}

func getPort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return defaultPort
}

// SetEnv sets the environment variables based on the running env.
func SetEnv(o *server.Options) {
	if os.Getenv("GAE_APPLICATION") == "" {
		port := getPort()
		o.HTTPAddr = fmt.Sprintf("0.0.0.0:%s", port)
		o.AdminAddr = fmt.Sprintf("0.0.0.0:%s", adminPort)
		return
	}
	o.FromGAEEnv()
	// TODO: read host from luci-config
	o.AuthServiceHost = "chrome-infra-auth-dev.appspot.com"
}
