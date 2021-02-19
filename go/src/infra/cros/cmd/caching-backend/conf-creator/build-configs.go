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
const (
	coordinator = iota
	backup
)

// configBuilder is a generic struct that generates output by applying the
// provided data.
type configBuilder struct {
	tmplName   string
	configTmpl string
	configData interface{}
}

// newConfigBuilder is the constructor for configBuilder.
func newConfigBuilder(tmplName, configTmpl string, configData interface{}) *configBuilder {
	return &configBuilder{
		tmplName:   tmplName,
		configTmpl: configTmpl,
		configData: configData,
	}
}

// buildConfig generates the final template data.
func (c *configBuilder) buildConfig() (string, error) {
	tmpl := template.Must(template.New(c.tmplName).Parse(c.configTmpl))
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, c.configData)
	if err != nil {
		return "", fmt.Errorf("Error while executing template: %s", err)
	}
	return buf.String(), nil
}

// KADConfingurableData contains necessary information to build the
// keepalived.conf for the node on which the service is being deployed.
type KADConfingurableData struct {
	role        int
	UnicastPeer string
	Vip         string
}

// IsCoordinator returns whether the current node functions as a
// coordinator or not.
func (c *KADConfingurableData) IsCoordinator() bool {
	return c.role == coordinator
}

// getKADConfingurableData returns keepalived configuration data.
func getKADConfingurableData(service *models.CachingService) (*KADConfingurableData, error) {
	k := &KADConfingurableData{}
	splitName := strings.Split(service.GetName(), "/")
	k.Vip = splitName[len(splitName)-1]
	switch {
	case nodeIP == service.GetPrimaryNode() || nodeName == service.GetPrimaryNode():
		k.role = coordinator
		k.UnicastPeer = service.GetSecondaryNode()
	case nodeIP == service.GetSecondaryNode() || nodeName == service.GetSecondaryNode():
		k.role = backup
		k.UnicastPeer = service.GetPrimaryNode()
	default:
		return nil, fmt.Errorf("Node is neither the primary nor the secondary")
	}
	return k, nil
}

// NginxConfingurableData contains necessary information to build the
// nginx.conf for the node on which the service is being deployed.
type NginxConfingurableData struct {
	role          int
	UnicastPeer   string
	Port          int32
	CacheSizeInGB uint
}

// IsCoordinator returns whether the current node functions as a
// coordinator or not.
func (c *NginxConfingurableData) IsCoordinator() bool {
	return c.role == coordinator
}

// getNginxConfingurableData returns nginx configuration data.
func getNginxConfingurableData(service *models.CachingService) (*NginxConfingurableData, error) {
	n := &NginxConfingurableData{
		CacheSizeInGB: *cacheSizeInGB,
		Port:          service.GetPort(),
	}
	switch {
	case nodeIP == service.GetPrimaryNode() || nodeName == service.GetPrimaryNode():
		n.role = coordinator
		n.UnicastPeer = service.GetSecondaryNode()
	case nodeIP == service.GetSecondaryNode() || nodeName == service.GetSecondaryNode():
		n.role = backup
		n.UnicastPeer = service.GetPrimaryNode()
	default:
		return nil, fmt.Errorf("Node is neither the primary nor the secondary")
	}
	return n, nil
}
