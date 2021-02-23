// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	models "infra/unifiedfleet/api/v1/models"
)

// Below constants indicate the role a node has in the caching backend.
type role int

const (
	coordinator role = iota
	backup
)

// isCoordinator determines whether the given role functions as a coordinator or
// not.
func isCoordinator(nodeRole role) bool {
	return nodeRole == coordinator
}

// nginxConfData contains information about the node which is necessary to
// create the nginx.conf file.
type nginxConfData struct {
	IsCoordinator bool
	UnicastPeer   string
	Port          int32
	CacheSizeInGB uint
}

// keepalivedConfData contains information about the node which is necessary to
// create the keepalived.conf file.
type keepalivedConfData struct {
	IsCoordinator bool
	UnicastPeer   string
	Vip           string
}

// buildConfig generates the final template data.
func buildConfig(configTmpl string, configData interface{}) (string, error) {
	tmpl := template.Must(template.New("base").Parse(configTmpl))
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, configData)
	if err != nil {
		return "", fmt.Errorf("error while executing template: %s", err)
	}
	return buf.String(), nil
}

// findService finds the correct caching service for the current
// node from a list of caching services.
func findService(services []*models.CachingService, currentNodeIP, currentNodeName string) (*models.CachingService, bool) {
	for _, service := range services {
		if currentNodeIP == service.GetPrimaryNode() || currentNodeIP == service.GetSecondaryNode() {
			return service, true
		}
	}
	return nil, false
}

// nodeVIP gets the virtual IP of the current node.
func nodeVIP(service *models.CachingService) string {
	// The service name is in the format cachingservice/<Virtual IP>. So do the
	// required string manipulation to obtain the virtual IP.
	splitName := strings.Split(service.GetName(), "/")
	return splitName[len(splitName)-1]
}
