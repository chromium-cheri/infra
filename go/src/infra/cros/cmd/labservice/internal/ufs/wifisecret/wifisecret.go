// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package wifisecret provides functionality to map DUTs to a wifi secret.
package wifisecret

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

// finder is a struct that finds secret (ssid, password etc) by given machine
// LSE, or DUT pool/zone.
type finder struct {
	expireMu sync.Mutex
	expire   time.Time

	// Client is the client of GCP Secret Manager.
	client    *secretmanager.Client
	ufsClient ufsapi.FleetClient // client to access UFS for machine data

	cache map[string]*labapi.WifiSecret // cache of secret name to secret content
	pools map[string]string             // cache of pool name to secret name
	zones map[string]string             // cache of zone name to secret name
}

// NewFinder creates a new instance of finder.
func NewFinder(ctx context.Context, c ufsapi.FleetClient) (*finder, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("new WifiSecret finder: %w", err)
	}
	return &finder{client: client, ufsClient: c}, nil
}

const defaultProjectID = "unified-fleet-system"

// GetSecretForMacine gets the secret content by given machine LSE.
func (f *finder) GetSecretForMacine(ctx context.Context, m *ufspb.MachineLSE) (*labapi.WifiSecret, error) {
	f.refresh(ctx)

	s := m.GetWifiSecret()
	if s == nil {
		return f.getDefaultSecret(ctx, m)
	}
	projectID := s.GetProjectId()
	secret := s.GetSecretName()

	if secret == "" {
		if projectID == "" {
			return nil, fmt.Errorf("getSecretForMacine(%q): can't get wifi secret: only project id is specified (%q)", m.GetHostname(), projectID)
		}
		return f.getDefaultSecret(ctx, m)
	}
	if projectID == "" {
		projectID = defaultProjectID
	}
	fullSecretName := formatFullSecretName(projectID, secret)
	r, err := f.getSecret(ctx, fullSecretName)
	if err != nil {
		return nil, fmt.Errorf("getSecretForMacine(%q): %w", m.GetHostname(), err)
	}
	return r, nil
}

// getSecret returns the WifiSecret for the given secret full name.
func (f *finder) getSecret(ctx context.Context, fullSecretName string) (*labapi.WifiSecret, error) {
	if s, found := f.cache[fullSecretName]; found {
		return s, nil
	}

	result, err := f.client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: fullSecretName,
	})
	if err != nil {
		return nil, fmt.Errorf("get secret %q: %w", fullSecretName, err)
	}
	s, err := parseSecret(result.Name, result.Payload.Data)
	if err != nil {
		return nil, fmt.Errorf("get secret %q: %w", fullSecretName, err)
	}
	f.cache[fullSecretName] = s
	return s, nil
}

// getDefaultSecret gets the secret of the pool/zone of the given machine LSE.
func (f *finder) getDefaultSecret(ctx context.Context, m *ufspb.MachineLSE) (*labapi.WifiSecret, error) {
	zone := m.GetZone()
	s, err := f.getSecretByZone(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("getDefaultSecret(%q): %w", m.GetHostname(), err)
	}
	return s, nil
}

// refresh refreshes the finder cache.
func (f *finder) refresh(ctx context.Context) {
	f.expireMu.Lock()
	defer f.expireMu.Unlock()

	now := time.Now()
	if now.Before(f.expire) {
		return
	}
	resp, err := f.ufsClient.ListDefaultWifis(ctx, &ufsapi.ListDefaultWifisRequest{})
	if err != nil {
		log.Printf("Default wifi refresh failed, retry in 10 min: %s", err)
		f.expire = now.Add(10 * time.Minute)
		return
	}
	f.cache = map[string]*labapi.WifiSecret{}
	f.pools = map[string]string{}
	f.zones = map[string]string{}
	for _, d := range resp.DefaultWifis {
		s := d.GetWifiSecret()
		version := formatFullSecretName(s.GetProjectId(), s.GetSecretName())
		switch x := d.GetScope().(type) {
		case *ufspb.DefaultWifi_Pool:
			f.pools[x.Pool] = version
		case *ufspb.DefaultWifi_Zone:
			f.zones[x.Zone.String()] = version
		}
	}
	f.expire = now.Add(30 * time.Minute)
}

// getSecretByZone returns the wifi secret for the given zone.
func (f *finder) getSecretByZone(ctx context.Context, zone string) (*labapi.WifiSecret, error) {
	version, found := f.zones[zone]
	if !found {
		return nil, nil
	}
	s, err := f.getSecret(ctx, version)
	if err != nil {
		return nil, fmt.Errorf("getSecretByZone(%q): %w", zone, err)
	}
	return s, nil
}

// formatFullSecretName returns the full secret name for the secret.
func formatFullSecretName(projectID, secret string) string {
	return fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectID, secret)
}

// parseSecret parses the secret content and returns an instance of WifiSecret.
func parseSecret(secretFullName string, content []byte) (*labapi.WifiSecret, error) {
	r := &labapi.WifiSecret{}
	// The secret is lines in format of '<key>=<value>', where key is case
	// insensitive.
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("parse secret: invalid line %q", line)
		}
		switch key, value := parts[0], parts[1]; strings.ToLower(key) {
		case "ssid":
			r.Ssid = value
		case "security":
			r.Security = value
		case "password":
			r.Password = value
		}
	}
	if r.Security == "" {
		return nil, fmt.Errorf("parse secret: unspecified security")
	}
	if r.Password == "" {
		return nil, fmt.Errorf("parse secret: unspecified password")
	}
	if r.Ssid == "" {
		// use the secret name, which is a part of the full name, as the SSID.
		// The full name format is
		// "project/<projectID>/name/<name>/version/<version>".
		r.Ssid = strings.Split(secretFullName, "/")[3]
	}
	return r, nil
}
