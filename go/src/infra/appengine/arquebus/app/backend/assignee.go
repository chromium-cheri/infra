// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.chromium.org/gae/service/memcache"
	"go.chromium.org/gae/service/urlfetch"
	"go.chromium.org/luci/common/clock"

	"infra/appengine/arquebus/app/backend/model"
	"infra/appengine/arquebus/app/config"
	"infra/monorailv2/api/api_proto"
)

var (
	// maxShiftCacheDuration is the maximum cache duration for shifts.
	//
	// This is to have caches updated even before the shift ends, just in
	// case the shift has been modified.
	maxShiftCacheDuration = 30 * time.Minute
)

type oncallShift struct {
	Primary     string   `json:"primary"`
	Secondaries []string `json:"secondaries"`
	Started     int64    `json:"update_unix_timestamp"`
}

func findAssigneeAndCCs(c context.Context, assigner *model.Assigner, task *model.Task) (assignee *monorail.UserRef, ccs []*monorail.UserRef, err error) {
	var assigneeSrcs, ccSrcs []config.UserSource
	var assignees []*monorail.UserRef
	if assigneeSrcs, err = assigner.Assignees(); err != nil {
		return
	}
	if ccSrcs, err = assigner.CCs(); err != nil {
		return
	}

	// resolve the user sources to find the assignee and ccs.
	if assignees, err = resolveUserSources(c, task, assigneeSrcs); err != nil {
		return
	}
	if len(assignees) > 0 {
		assignee = assignees[0]
	}
	if ccs, err = resolveUserSources(c, task, ccSrcs); err != nil {
		return
	}
	return
}

func resolveUserSources(c context.Context, task *model.Task, sources []config.UserSource) (users []*monorail.UserRef, err error) {
	var userRefs []*monorail.UserRef
	for _, source := range sources {
		if oncall := source.GetOncall(); oncall != nil {
			if userRefs, err = findOncallers(c, task, oncall); err != nil {
				return
			}
			users = append(users, userRefs...)
		} else if email := source.GetEmail(); email != "" {
			task.WriteLog(c, "Found Monorail User %s", email)
			users = append(users, &monorail.UserRef{DisplayName: email})
		}
	}
	return
}

func getCachedShift(c context.Context, key string, shift *oncallShift) error {
	item, err := memcache.GetKey(c, key)
	if err == nil {
		return json.Unmarshal(item.Value(), shift)
	}
	return err
}

func saveShiftCache(c context.Context, key string, shift *oncallShift) error {
	item := memcache.NewItem(c, key)
	bytes, err := json.Marshal(shift)
	if err != nil {
		return err
	}
	// TODO(crbug/849469), if RotaNG provides an RPC to return
	// the end timestamp of a shift, then update this logic.
	//
	// Estimate the end timestamp of the shift, assuming that the duration
	// of a shift is 8 hours long.
	end := time.Unix(shift.Started, 0).Add(8 * time.Hour)
	expiration := maxShiftCacheDuration

	// If end is before now, then it must be that either
	// - the estimation is wrong, or
	// - rotang returned stale shift.
	// Set the cache duration with maxShiftCacheDuration in such a case.
	if end.After(clock.Now(c).UTC()) {
		remaining := end.Sub(time.Unix(shift.Started, 0))
		if remaining <= expiration {
			expiration = remaining
		}
	}
	item.SetValue(bytes).SetExpiration(expiration)
	return memcache.Set(c, item)
}

func findShift(c context.Context, task *model.Task, rotation string) (*oncallShift, error) {
	var shift oncallShift
	u := fmt.Sprintf(
		"https://%s/legacy/%s.json", config.Get(c).RotangHostname, rotation,
	)
	// ignore cache lookup failures, but log the error.
	err := getCachedShift(c, u, &shift)
	if err == nil {
		task.WriteLog(c, "Found the shift in cache: %+v", shift)
		return &shift, nil
	}
	task.WriteLog(c, "Cache lookup failed for the shift: %s", err.Error())
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	// Associate the request with the context, expecting that it the context
	// is set with a timeout.
	req = req.WithContext(c)
	client := &http.Client{Transport: urlfetch.Get(c)}
	task.WriteLog(
		c, "Query the current shift information for rotation %s", rotation,
	)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&shift); err != nil {
		return nil, err
	}
	if err := saveShiftCache(c, u, &shift); err != nil {
		// ignore cache save failures, but log the error.
		task.WriteLog(c, "Failed to cache the shift; %s", err.Error())
	}

	return &shift, nil
}

func findOncallers(c context.Context, task *model.Task, oncall *config.Oncall) (oncallers []*monorail.UserRef, err error) {
	var shift *oncallShift
	shift, err = findShift(c, task, oncall.Rotation)
	if err != nil {
		return nil, err
	}
	switch oncall.GetPosition() {
	case config.Oncall_Primary:
		if shift.Primary != "" {
			oncallers = append(oncallers, &monorail.UserRef{
				DisplayName: shift.Primary},
			)
			task.WriteLog(
				c, "Found primary oncaller %s of %s: ",
				shift.Primary, oncall.Rotation,
			)
		}
	case config.Oncall_Secondary:
		for _, secondary := range shift.Secondaries {
			if secondary != "" {
				oncallers = append(oncallers, &monorail.UserRef{
					DisplayName: secondary},
				)
				task.WriteLog(
					c, "Found secondary oncaller %s of %s: ",
					secondary, oncall.Rotation,
				)
			}
		}
	}
	return
}
