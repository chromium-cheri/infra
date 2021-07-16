// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	ufsmodels "infra/unifiedfleet/api/v1/models"
)

// configFile represents a config file on disk and some operations related to it.
type configFile struct {
	path            string
	contentWritten  string
	contentToCommit string
	postWriteHook   func()
}

// WriteOnChange writes the content to disk when it is changed and triggers post
// write actions if there's any.
// It's not thread safe.
func (c *configFile) WriteOnChange() error {
	if c.contentToCommit == c.contentWritten {
		log.Printf("Skip writing to %s since no changes", c.path)
		return nil
	}
	if err := ioutil.WriteFile(c.path, []byte(c.contentToCommit), 0644); err != nil {
		return fmt.Errorf("write conf to file %q: %s", c.path, err)
	}
	c.contentWritten = c.contentToCommit
	log.Printf("Write configure file %q successfully", c.path)

	if c.postWriteHook != nil {
		log.Printf("Triggering post write action for %q", c.path)
		c.postWriteHook()
	}
	return nil
}

// Below constants indicate the role a node has in the caching backend.
type role int

const (
	unknown role = iota
	active
	backup
)

// nginxConfData contains information about the node which is necessary to
// create the nginx.conf file.
type nginxConfData struct {
	configFile
	UpstreamHost   string
	VirtualIP      string
	WorkerCount    uint
	CacheSizeInGB  int
	GSAServerCount int
	GSAInitialPort int
	confContent    string
}

// Ports returns a slice of ports for the gs_archive_server upstream or backup
// list.
func (n nginxConfData) Ports() []int {
	var ports []int
	for i := 0; i < n.GSAServerCount; i++ {
		ports = append(ports, n.GSAInitialPort+i)
	}
	return ports
}

// BuildConfig builds configuration for Nginx according to UFS settings and
// current node role.
func (n *nginxConfData) BuildConfig(uc *ufsConf, r role) error {
	n.VirtualIP = uc.virutalIP
	if r == active {
		n.UpstreamHost = net.JoinHostPort(uc.secondaryIP, strconv.Itoa(uc.port))
	} else {
		n.UpstreamHost = ""
	}
	d, err := buildConfig(nginxTemplate, n)
	if err != nil {
		return fmt.Errorf("build nginx config: %s", err)
	}
	n.contentToCommit = d
	return nil
}

// reloadNginx signals Nginx to reload its configuration.
func reloadNginx() {
	go func() {
		for {
			if err := sendSIGHUPToProcess("nginx: master"); err != nil {
				log.Printf("Reload Nginx: %s", err)
				time.Sleep(time.Minute)
			} else {
				log.Printf("Sent SIGHUP to Nginx")
				return
			}
		}
	}()
}

// keepalivedConfData contains information about the node which is necessary to
// create the keepalived.conf file.
type keepalivedConfData struct {
	configFile
	Interface   string
	UnicastPeer string
	VirtualIP   string
	State       string
	Priority    int32
	confContent string
}

// BuildConfig builds configuration for keepalived according to UFS settings and
// current node role.
func (k *keepalivedConfData) BuildConfig(uc *ufsConf, r role) error {
	k.VirtualIP = uc.virutalIP
	switch r {
	case active:
		k.UnicastPeer = uc.secondaryIP
		// Keepalived configuration uses the following non-inclusive language.
		k.State = "MASTER"
		k.Priority = 150
	case backup:
		k.UnicastPeer = uc.primaryIP
		k.State = "BACKUP"
		k.Priority = 100
	default:
		panic("node is neither the primary nor the secondary")
	}
	d, err := buildConfig(keepalivedTemplate, k)
	if err != nil {
		return fmt.Errorf("build keepalived config: %s", err)
	}
	k.contentToCommit = d
	return nil
}

// reloadKeepalived signals keepalived to reload its configuration.
func reloadKeepalived() {
	go func() {
		for {
			if err := sendSIGHUPToProcess("keepalived -f"); err != nil {
				log.Printf("Reload keepalived: %s", err)
				time.Sleep(time.Minute)
			} else {
				log.Printf("Sent SIGHUP to keepalived")
				return
			}
		}
	}()
}

// buildConfig generates the final template data.
func buildConfig(configTmpl string, configData interface{}) (string, error) {
	var buf bytes.Buffer
	tmpl := template.Must(template.New("base").Parse(configTmpl))
	if err := tmpl.Execute(&buf, configData); err != nil {
		return "", fmt.Errorf("error while executing template: %s", err)
	}
	return buf.String(), nil
}

// findService finds the correct caching service for the current
// node from a list of caching services.
func findService(services []*ufsmodels.CachingService, nodeIP, nodeName string) (*ufsmodels.CachingService, role, bool) {
	for _, service := range services {
		if nodeIP == service.GetPrimaryNode() || nodeName == service.GetPrimaryNode() {
			return service, active, true
		}
		if nodeIP == service.GetSecondaryNode() || nodeName == service.GetSecondaryNode() {
			return service, backup, true
		}
	}
	return nil, unknown, false
}

// nodeVirtualIP gets the virtual IP of the current node.
func nodeVirtualIP(service *ufsmodels.CachingService) (string, error) {
	// The service name is in the format cachingservice/<hostname>. So do the
	// required string manipulation to obtain the name.
	splitName := strings.Split(service.GetName(), "/")
	name := splitName[len(splitName)-1]
	vip, err := lookupHost(name)
	if err != nil {
		return "", fmt.Errorf("get node virtual IP of %q: %s", name, err)
	}
	return vip, nil
}

// lookupHost looks up the IP address of the provided host by using the local
// resolver.
func lookupHost(hostname string) (string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", fmt.Errorf("lookup IP of %q: %s", hostname, err)
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("lookup IP of %q: No addresses found", hostname)
	}
	return addrs[0], nil
}
