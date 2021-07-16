// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This package creates the configuration files for nginx and keepalived used
// in the caching backend in Chrome OS fleet labs.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	ufsmodels "infra/unifiedfleet/api/v1/models"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

var (
	keepalivedConfigFilePath = flag.String("keepalived-conf", "/mnt/conf/keepalived/keepalived.conf", "Path to where keepalived.conf should be created.")
	nginxConfigFilePath      = flag.String("nginx-conf", "/mnt/conf/nginx/nginx.conf", "Path to where nginx.conf should be created.")
	serviceAccountJSONPath   = flag.String("service-account", "/creds/service_accounts/artifacts-downloader-service-account.json", "Path to the service account JSON key file.")
	ufsService               = flag.String("ufs-host", "ufs.api.cr.dev", "Host of the UFS service.")
	cacheSizeInGB            = flag.Uint("nginx-cache-size", 750, "The size of nginx cache in GB.")
	nginxWorkerCount         = flag.Uint("nginx-worker-count", 0, "The nginx worker processes configuration (use '0' for 'auto'). (default 0)")
	gsaServerCount           = flag.Uint("gsa-server-count", 1, "The number of upstream gs_archive_server instances to be added in nginx-conf.")
	gsaInitialPort           = flag.Uint("gsa-initial-port", 18000, "The port number for the first instance of the gs_archive_server in nginx.conf. Port number will increase by 1 for all subsequent entries.")
	keepalivedInterface      = flag.String("keepalived-interface", "bond0", "The interface keepalived listens on.")
	ufsCheckInterval         = flag.Int("ufs-check-interval", 0,
		"The interval (in seconds) between each check against UFS. Once changes detected, we reload Nginx and keepalived automatically. Specifying 0 means only run once and exit immediately. (default 0)")
)

var (
	nodeIP   = os.Getenv("NODE_IP")
	nodeName = os.Getenv("NODE_NAME")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
	log.Printf("Exiting successfully")
}

func innerMain() error {
	flag.Parse()
	if nodeIP == "" {
		return fmt.Errorf("environment variable NODE_IP missing,")
	}
	if nodeName == "" {
		return fmt.Errorf("environment variable NODE_NAME missing,")
	}
	n := &nginxConfData{
		configFile: configFile{
			path: *nginxConfigFilePath,
		},
		WorkerCount: *nginxWorkerCount,
		// TODO(sanikak): Define types to make the unit clearer.
		// E.g.  type gigabyte int.
		CacheSizeInGB:  int(*cacheSizeInGB),
		GSAServerCount: int(*gsaServerCount),
		GSAInitialPort: int(*gsaInitialPort),
	}
	k := &keepalivedConfData{
		configFile: configFile{
			path: *keepalivedConfigFilePath,
		},
		Interface: *keepalivedInterface,
	}
	// Enable config file auto-reload when we run in loop mode.
	if *ufsCheckInterval != 0 {
		n.configFile.postWriteHook = reloadNginx
		k.configFile.postWriteHook = reloadKeepalived
	}

	for {
		err := runOnce(n, k)
		if *ufsCheckInterval == 0 {
			return err
		}
		if err != nil {
			log.Printf("Ran once with error: %s", err)
		} else {
			log.Printf("Ran once successfully")
		}
		time.Sleep(time.Duration(*ufsCheckInterval) * time.Second)
	}
}

func runOnce(n *nginxConfData, k *keepalivedConfData) error {
	if err := checkUFSAndConfig(n, k); err != nil {
		return err
	}
	if err := n.WriteOnChange(); err != nil {
		return err
	}
	if err := k.WriteOnChange(); err != nil {
		return err
	}
	return nil
}

// checkUFSAndConfig fetches config data from UFS and generate config for
// Nginx and keepalived.
func checkUFSAndConfig(n *nginxConfData, k *keepalivedConfData) error {
	log.Println("Getting caching service information from UFS...")
	services, err := getCachingServices()
	if err != nil {
		return fmt.Errorf("check UFS and config: %s", err)
	}
	service, currentRole, ok := findService(services, nodeIP, nodeName)
	if !ok {
		log.Println("creating non-operational config for nginx and keepalived due to no caching service for this node found in UFS")
		n.contentToCommit = noOpNginxTemplate
		k.contentToCommit = noOpKeepalivedTemplate
		return nil
	}
	conf, err := processUFSData(service)
	if err != nil {
		return fmt.Errorf("check UFS and config: %s", err)
	}
	if err := n.BuildConfig(conf, currentRole); err != nil {
		return fmt.Errorf("check UFS and config: %s", err)
	}

	if s := service.GetState(); s != ufsmodels.State_STATE_SERVING {
		log.Printf("Didn't config keepalived since the service state in UFS isn't STATE_SERVING (%s instead)", s)
		k.confContent = noOpKeepalivedTemplate
		return nil
	}
	if err := k.BuildConfig(conf, currentRole); err != nil {
		return fmt.Errorf("check UFS and config: %s", err)
	}
	return nil
}

// getCachingServiceFromUFS gets all caching services listed in the UFS.
func getCachingServices() ([]*ufsmodels.CachingService, error) {
	ctx := context.Background()
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	o := auth.Options{
		Method:                 auth.ServiceAccountMethod,
		ServiceAccountJSONPath: *serviceAccountJSONPath,
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	hc, err := a.Client()
	if err != nil {
		return nil, fmt.Errorf("could not establish HTTP client: %s", err)
	}
	ic := ufsapi.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: *ufsService,
		Options: &prpc.Options{
			UserAgent: "caching-backend/3.0.0", // Any UserAgent with version below 3.0.0 is unsupported by UFS.
		},
	})
	res, err := ic.ListCachingServices(ctx, &ufsapi.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("query to UFS failed: %s", err)
	}
	return res.GetCachingServices(), nil
}

// ufsConf has all processed data (e.g. IP instead of hostname) we need to
// generate config files.
type ufsConf struct {
	virutalIP   string
	primaryIP   string
	secondaryIP string
	port        int
}

// processUFSData process the service data fetched from UFS, e.g. get the
// virtual IP from the resource name, resolve IPs from hostnames, etc.
func processUFSData(service *ufsmodels.CachingService) (*ufsConf, error) {
	// The service name is in the format cachingservice/<hostname>. So do the
	// required string manipulation to obtain the name.
	splitName := strings.Split(service.GetName(), "/")
	name := splitName[len(splitName)-1]
	var err error
	virutalIP, err := lookupHost(name)
	if err != nil {
		return nil, fmt.Errorf("process virtual IP of %q: %s", name, err)
	}

	primaryIP, err := lookupHost(service.GetPrimaryNode())
	if err != nil {
		return nil, fmt.Errorf("process primary node IP: %s", err)
	}
	secondaryIP, err := lookupHost(service.GetSecondaryNode())
	if err != nil {
		return nil, fmt.Errorf("process secondary node IP: %s", err)
	}
	return &ufsConf{
		virutalIP:   virutalIP,
		primaryIP:   primaryIP,
		secondaryIP: secondaryIP,
		port:        int(service.GetPort())}, nil
}
