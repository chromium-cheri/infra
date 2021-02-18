// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strings"

	models "infra/unifiedfleet/api/v1/models"
)

const (
	coordinator = iota
	backup
)

// ConfingurableData contains necessary information about the node on which the
// service is being deployed.
type ConfingurableData struct {
	Name          string
	IP            string
	UnicastPeer   string
	Vip           string
	Port          int32
	role          int
	CacheSizeInGB string
}

// IsCoordinator returns whether the current node functions as a
// coordinator or not.
func (c *ConfingurableData) IsCoordinator() bool {
	return c.role == coordinator
}

// buildNginxConfig creates the nginx.conf file.
func buildNginxConfig(data *ConfingurableData) error {
	tmpl := template.Must(template.New("nginxConf").Parse(nginxTemplate))
	tmplContent, err := innerBuildConfig(data, tmpl)
	if err != nil {
		return fmt.Errorf("Error building nginx.conf template: %s", err)
	}
	if err = createConfigFile(tmplContent, *nginxConfigFilePath); err != nil {
		return fmt.Errorf("Error creating %s: %s", *nginxConfigFilePath, err)
	}
	return nil
}

// buildKeepalivedConfig creates the keepalived.conf file.
func buildKeepalivedConfig(data *ConfingurableData) error {
	tmpl := template.Must(template.New("keepalivedConf").Parse(keepalivedTemplate))
	tmplContent, err := innerBuildConfig(data, tmpl)
	if err != nil {
		return fmt.Errorf("Error building keepalived.conf template: %s", err)
	}
	if err = createConfigFile(tmplContent, *keepalivedConfigFilePath); err != nil {
		return fmt.Errorf("Error creating %s: %s", *keepalivedConfigFilePath, err)
	}
	return nil
}

// innerBuildConfig generates content from the given template and data.
func innerBuildConfig(data *ConfingurableData, tmpl *template.Template) (string, error) {
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, data)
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

// getConfingurableData returns nginx configuration data by querying the UFS.
func getConfingurableData(service *models.CachingService) (*ConfingurableData, error) {
	c := &ConfingurableData{
		Name:          service.GetName(),
		Port:          service.GetPort(),
		CacheSizeInGB: *cacheSizeInGB,
	}
	splitName := strings.Split(service.GetName(), "/")
	c.Vip = splitName[len(splitName)-1]
	switch {
	case nodeIP == service.GetPrimaryNode() || nodeName == service.GetPrimaryNode():
		c.role = coordinator
		c.UnicastPeer = service.GetSecondaryNode()
	case nodeIP == service.GetSecondaryNode() || nodeName == service.GetSecondaryNode():
		c.role = backup
		c.UnicastPeer = service.GetPrimaryNode()
	default:
		return nil, fmt.Errorf("Node is neither the primary nor the secondary")
	}
	return c, nil
}
