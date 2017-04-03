// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"github.com/luci/gae/service/datastore"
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
	ID         string         `gae:"$id"`
	ServiceKey *datastore.Key `gae:"$parent"`
	Open       bool
	StartTime  string
	EndTime    string
	Severity   int
}

// Service contains basic service information and a list of its incidents' ids.
type Service struct {
	ID          string `gae:"$id"` // eg. "monorail", "som"
	Name        string // eg. "Monorail", "Sheriff-O-Matic"
	SLA         string
	IncidentIDs []string
}

// GetIncident gets the specified ServiceIncident from datastore.
func GetIncident(ctx *router.Context, id string, serviceID string) (ServiceIncident, error) {
	c := ctx.Context
	service := Service{ID: serviceID}
	serviceKey, err := datastore.KeyForObjErr(c, service)
	incident := ServiceIncident{ID: id, ServiceKey: serviceKey}
	if err != nil {
		logging.Infof(c, "Error getting service key: %v", err)
		return incident, err
	}

	incident.ServiceKey = serviceKey
	if err := datastore.Get(c, &incident); err != nil {
		logging.Infof(
			c, "Error getting ServiceIncident entity: %v", err)
		if err == datastore.ErrNoSuchEntity {
			return incident, err
		}
	}
	return incident, nil
}

// GetService gets the specified Service from datastore.
func GetService(ctx *router.Context, serviceID string) (Service, error) {
	c := ctx.Context
	service := Service{ID: serviceID}
	if err := datastore.Get(c, &service); err != nil {
		logging.Infof(c, "Error getting Service entity: %v", err)
		if err == datastore.ErrNoSuchEntity {
			return service, err
		}
	}
	return service, nil
}
