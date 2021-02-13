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

var (
	nodeName                 = os.Getenv("NODE_NAME")
	cacheSizeInGB            = os.Getenv("CACHE_SIZE_IN_GB")
	nginxConfigFilePath      = os.Getenv("NGINX_CONFIG_FILE_PATH")
	keepalivedConfigFilePath = os.Getenv("KEEPALIVED_CONFIG_FILE_PATH")
)

// ConfingurableData comment here.
type ConfingurableData struct {
	Name          string
	Vip           string
	Port          int32
	Backup        bool
	CacheSizeInGB string
	State         string
	Priority      int32
}

// buildConfig creates the nginx.conf file.
func buildConfig(confTmpl string, data *ConfingurableData) {
	switch {
	case confTmpl == "nginx":
		tmpl, err := template.New("nginxConf").Parse(nginxTemplate)
		if err != nil {
			panic(fmt.Sprintf("Could not parse nginx.conf template: %s", err))
		}
		innerBuildConfig(data, tmpl, nginxConfigFilePath)
	case confTmpl == "keepalived":
		tmpl, err := template.New("keepalivedConf").Parse(keepalivedTemplate)
		if err != nil {
			panic(fmt.Sprintf("Could not parse keepalived.conf template: %s", err))
		}
		innerBuildConfig(data, tmpl, keepalivedConfigFilePath)
	default:
		panic(fmt.Sprintf("Provided template option %s is invalid.", confTmpl))
	}
}

func innerBuildConfig(data *ConfingurableData, tmpl *template.Template, confFilePath string) {
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, data)
	if err != nil {
		panic(fmt.Sprintf("Error while executing template: %s", err))
	}
	tmplContent := buf.String()
	f, err := os.Create(confFilePath)
	if err != nil {
		panic(fmt.Sprintf("Error while creating %s: %s", confFilePath, err))
	}
	defer f.Close()
	_, err = f.WriteString(tmplContent)
	if err != nil {
		panic(fmt.Sprintf("Eror while writing into %s: %s", confFilePath, err))
	}
}

// getConfingurableData returns nginx configuration data by querying the UFS.
func getConfingurableData(service *models.CachingService, currAddr string) *ConfingurableData {
	splitName := strings.Split(service.GetName(), "/")
	vip := splitName[len(splitName)-1]
	backupNode := getIfBackupNode(currAddr, service.GetPrimaryNode(), service.GetSecondaryNode())
	state := "BACKUP"
	if !backupNode {
		state = "MASTER"
	}
	return &ConfingurableData{
		Name:          service.GetName(),
		Vip:           vip,
		Port:          service.GetPort(),
		Backup:        backupNode,
		CacheSizeInGB: cacheSizeInGB,
		State:         state,
		Priority:      int32(255),
	}
}

// getIfBackupNode checks if the current node is a promary node or a seconday node.
func getIfBackupNode(curNodeAddr string, priNodeAddr, secNodeAddr string) bool {
	switch {
	case curNodeAddr == priNodeAddr:
		return false
	case curNodeAddr == secNodeAddr:
		return true
	default:
	}
	panic(fmt.Sprintf("ufs_hook: Node is neither the primary nor the secondary"))
}
