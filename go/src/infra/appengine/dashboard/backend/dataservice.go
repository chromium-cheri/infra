// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"
)

const (
	// alertRed represents paging alerts.
	alertRed = 1
	// alertYellow represents email alerts.
	alertYellow = 2
)

var (
	serviceIDs = []string{"monorail", "som"}
)

// ServiceIncident contains incident details and its parent service key.
type ServiceIncident struct {
	ID         string  `gae:"$id"`
	ServiceKey *ds.Key `gae:"$parent"`
	Open       bool
	StartTime  string
	EndTime    string
	Severity   int
}

// Service contains basic service information a list of its incidents' ids.
type Service struct {
	ID          string `gae:"$id"`
	Name        string
	SLA         string
	IncidentIDs []string
}

// GetIncident gets the specified ServiceIncident from datastore.
func GetIncident(ctx *router.Context, id string, serviceID string) (ServiceIncident, error) {
	c := ctx.Context
	service := Service{ID: serviceID}
	serviceKey, err := ds.KeyForObj(c, service)
	if err != nil {
		logging.Infof(c, "Error getting service key: %v", err)
	}

	incident := ServiceIncident{ID: id, ServiceKey: serviceKey}
	if err := ds.Get(c, incident); err != nil {
		logging.Infof(c, "Error getting incident entity: %v", err)
		return nil, err
	}
	return incident, nil
}

// GetService gets the specified Service from datastore.
func GetService(ctx *router.Context, serviceID string) (Service, error) {
	c := ctx.Context
	service := Service{ID: serviceID}
	if err := ds.Get(c, service); err != nil {
		if err == ds.ErrNoSuchEntity {
			logging.Infof(c, "Entity does not exist: %v", err)
			return nil, err
		}
		logging.Infof(c, "Error getting service entity: %v", err)
	}
	return service, nil
}

// GetServices gets all of the specified services from datastore.
func GetServices(ctx *router.Context, serviceIDs string) []Service {
	c := ctx.Context
	services := []Service{}
	for _, serviceID := range serviceIDs {
		service, err := GetService(ctx, serviceID)
		if err == nil {
			services = append(service)
		}
	}
	return services
}

// UpdateSLA updates the specified service's sla.
func UpdateSLA(ctx *router.Context, serviceID string, sla string) error {
	c := ctx.Context
	service, err := GetService(ctx, serviceID)
	if err != nil {
		return err
	}

	service.SLA = sla

	if err = ds.Put(c, service); err != nil {
		logging.Infof(c, "Error updating SLA: %v", err)
		return err
	}
	return nil
}
