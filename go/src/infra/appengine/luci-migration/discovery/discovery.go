// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package discovery files bugs and registers builders in the storage.
package discovery

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"golang.org/x/net/context"
	"google.golang.org/api/googleapi"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/milo/api/proto"

	"infra/appengine/luci-migration/bugs"
	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"
)

const monorailProject = "chromium"

// Builders finds and registers new builders.
type Builders struct {
	Monorail         bugs.ClientFactory
	MonorailHostname string

	Buildbot milo.BuildbotClient

	DatastoreOpSem parallel.Semaphore // bounds parallel datastore operations
}

// Discover fetches builder names of the master and registers new ones in the
// storage.
func (d *Builders) Discover(c context.Context, master *config.Master) error {
	logging.Infof(c, "discovering new builders")

	// Fetch builder names of a master.
	names, err := d.fetchBuilderNames(c, master)
	if err != nil {
		return errors.Annotate(err, "could not fetch builder names from master %s", master.Name).Err()
	}
	toRegister := stringset.NewFromSlice(names...)

	return parallel.FanOutIn(func(work chan<- func() error) {
		dsWork := func(title, builder string, f func() error) {
			work <- func() error {
				c := logging.SetField(c, "builder", builder)
				logging.Infof(c, "%s", title)
				if d.DatastoreOpSem != nil {
					d.DatastoreOpSem.Lock()
					defer d.DatastoreOpSem.Unlock()
				}
				if err := f(); err != nil {
					logging.WithError(err).Errorf(c, "failed to %s", title)
				}
				return nil
			}
		}

		q := storage.BuilderMasterFilter(c, nil, master.Name)
		err := datastore.RunBatch(c, 32, q, func(b *storage.Builder) error {
			// If we "lost" a Buildbot builder and there is no data from the LUCI builder, it may have
			// been deleted or renamed, or there was a blip in liveness signal.
			//  * In the former case, we just want to delete the builder entity.
			//  * In the latter case, we will restore the builder entity when it signals life again with
			//    no LUCI data loss.
			// If there is data from the LUCI builder, we want to retain the builder entity so there is a
			// record of the builder, and not mark the bug as fixed (in case the builder returns).
			if !toRegister.Del(b.ID.Builder) && b.Migration.Status == storage.StatusNoData {
				dsWork("delete lost Buildbot builder", b.ID.Builder, func() error {
					return d.deleteBuilder(c, b)
				})
			}
			return nil
		})
		if err != nil {
			work <- func() error { return err }
			return
		}
		toRegister.Iter(func(name string) bool {
			dsWork("register builder", name, func() error {
				return d.registerBuilder(c, master, name)
			})
			return true
		})
	})
}

func (d *Builders) deleteBuilder(c context.Context, builder *storage.Builder) error {
	builder.Migration = storage.BuilderMigration{
		Status: storage.StatusUnknown,
	}
	if err := bugs.PostComment(c, d.Monorail, builder); err != nil {
		return errors.Annotate(err, "could not update bug status").Err()
	}

	return datastore.Delete(c, builder)
}

func (d *Builders) registerBuilder(c context.Context, master *config.Master, name string) error {
	builder := &storage.Builder{
		ID:             bid(master.Name, name),
		SchedulingType: master.SchedulingType,
		OS:             master.Os,
	}

	// Check that the builder entity does not already exist.
	if err := datastore.Get(c, builder); err != datastore.ErrNoSuchEntity {
		return err
	}

	// Create a Monorail issue.
	if deadline, ok := c.Deadline(); ok {
		if deadline.Sub(clock.Now(c)) < time.Minute {
			// Do not start creating a bug if we don't have much time
			return fmt.Errorf("too close to deadline")
		}

	}
	builder.IssueID.Hostname = d.MonorailHostname
	builder.IssueID.Project = monorailProject
	if err := bugs.CreateBuilderBug(c, d.Monorail, builder); err != nil {
		return errors.Annotate(err, "could not create a monorail bug for builder %q", &builder.ID).Err()
	}

	return datastore.Put(c, builder)
}

type masterJSON struct {
	Builders map[string]struct{}
}

func (d *Builders) fetchBuilderNames(c context.Context, master *config.Master) (names []string, err error) {
	// this is inefficient, but there is no better API
	res, err := d.Buildbot.GetCompressedMasterJSON(c, &milo.MasterRequest{
		Name:        master.Name,
		NoEmulation: true,
	})
	switch apiErr, _ := err.(*googleapi.Error); {
	case apiErr != nil && apiErr.Code == http.StatusNotFound:
		// Entire master was deleted. Treat it as there are no builders.
		return nil, nil
	case err != nil:
		return nil, errors.Annotate(err, "GetCompressedMasterJSON RPC failed").Err()
	}

	ungzip, err := gzip.NewReader(bytes.NewReader(res.Data))
	if err != nil {
		return nil, err
	}
	defer func() {
		if e := ungzip.Close(); e != nil && err == nil {
			err = e
		}
	}()

	var masterJSON masterJSON
	if err := json.NewDecoder(ungzip).Decode(&masterJSON); err != nil {
		return nil, err
	}

	builders := make([]string, 0, len(masterJSON.Builders))
	for b := range masterJSON.Builders {
		builders = append(builders, b)
	}
	sort.Strings(builders)
	return builders, nil
}

func bid(master, builder string) storage.BuilderID {
	return storage.BuilderID{Master: master, Builder: builder}
}
