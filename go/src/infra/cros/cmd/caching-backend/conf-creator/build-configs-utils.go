// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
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

// findServiceForCurrentNode find the correct caching service for the current
// node from a list of caching srevices.
func findServiceForCurrentNode(services []*models.CachingService, currentNodeIP, currentNodeName string) (*models.CachingService, bool) {
	for _, service := range services {
		if currentNodeIP == service.GetPrimaryNode() || currentNodeName == service.GetSecondaryNode() {
			return service, true
		}
	}
	log.Println("Could not locate caching service for this node in ufs")
	return nil, false
}

// getNodeRoleAndPeer gets the role and peer for the current node.
func getNodeRoleAndPeer(service *models.CachingService, currentNodeIP, currentNodeName string) (role, string, error) {
	switch {
	case currentNodeIP == service.GetPrimaryNode() || currentNodeName == service.GetPrimaryNode():
		return coordinator, service.GetSecondaryNode(), nil
	case currentNodeIP == service.GetSecondaryNode() || currentNodeName == service.GetSecondaryNode():
		return backup, service.GetPrimaryNode(), nil
	default:
		return 0, "", fmt.Errorf("Node is neither the primary nor the secondary")
	}
}

// getNodeVIP gets the virtual IP of the current node.
func getNodeVIP(service *models.CachingService) string {
	// The service name is in the format cachingservice/<Virtual IP>. So do the
	// required string manipulation to obtain the virtual IP.
	splitName := strings.Split(service.GetName(), "/")
	return splitName[len(splitName)-1]
}

// generateNginxConf generates the contents of the nginx.conf file.
func generateNginxConf(nodeRole role, peer string, port int32, cacheSize uint, nginxTmpl string) (string, error) {
	data := struct {
		IsCoordinator bool
		UnicastPeer   string
		Port          int32
		CacheSizeInGB uint
	}{
		isCoordinator(nodeRole),
		peer,
		port,
		cacheSize,
	}
	return buildConfig("nginxConf", nginxTmpl, data)
}

// generateKeepalivedConf generates the contents of the keepalived.conf file.
func generateKeepalivedConf(nodeRole role, peer, vip, keepalivedTmpl string) (string, error) {
	data := struct {
		IsCoordinator bool
		UnicastPeer   string
		Vip           string
	}{
		isCoordinator(nodeRole),
		peer,
		vip,
	}
	return buildConfig("keepalivedConf", keepalivedTmpl, data)
}

// buildConfig generates the final template data.
func buildConfig(tmplName, configTmpl string, configData interface{}) (string, error) {
	tmpl := template.Must(template.New(tmplName).Parse(configTmpl))
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, configData)
	if err != nil {
		return "", fmt.Errorf("Error while executing template: %s", err)
	}
	return buf.String(), nil
}

// createConfigFile creates the config file.
func createConfigFile(tmplContent, confFilePath string) error {
	f, err := os.Create(confFilePath)
	if err != nil {
		return fmt.Errorf("Error while creating %s: %s", confFilePath, err)
	}
	defer f.Close()
	_, err = f.WriteString(tmplContent)
	if err != nil {
		return fmt.Errorf("Error while writing into %s: %s", confFilePath, err)
	}
	return nil
}
