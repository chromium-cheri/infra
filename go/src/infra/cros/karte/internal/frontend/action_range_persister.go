// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"

	cloudBQ "cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/karte/internal/idserialize"
)

// actionRangePersister is a structure that manages an attempt to persist a range of actions.
//
// > a := &actionRangePersister{}
// > if err := a.init(ctx); err != nil {
// >   return errors.Annotate(err, "my awesome function").Err()
// > }
type actionRangePersister struct {
	// inputs
	start  idserialize.IDInfo
	stop   idserialize.IDInfo
	bq     bqPersister
	stride int
	// data
	actionNameRangeQuery *ActionEntitiesQuery
	ancillaryData        ActionQueryAncillaryData
	tally                int
}

// init gathers up all the observations and actions and persists them.
func (a *actionRangePersister) init(ctx context.Context) error {
	if err := a.makeQuery(); err != nil {
		return errors.Annotate(err, "init").Err()
	}
	if err := a.persistActions(ctx); err != nil {
		return errors.Annotate(err, "init").Err()
	}
	if _, err := a.persistObservations(ctx); err != nil {
		return errors.Annotate(err, "init").Err()
	}
	return nil
}

// getStride gets the current stride or the default if the stride is invalid.
// The stride is the number of datastore records that are traversed at once.
func (a *actionRangePersister) getStride() int {
	const defaultStride = 10000
	if a.stride <= 0 {
		return defaultStride
	}
	return a.stride
}

// makeQuery makes a query and attaches it to the persister.
func (a *actionRangePersister) makeQuery() error {
	q, err := newActionNameRangeQuery(a.start, a.stop)
	if err != nil {
		return errors.Annotate(err, "make query").Err()
	}
	a.actionNameRangeQuery = q
	return nil
}

// insertBatch inserts a batch of actions into BigQuery.
func (a *actionRangePersister) insertBatch(ctx context.Context, ents []*ActionEntity) error {
	if len(ents) == 0 {
		return nil
	}
	valueSavers := make([]cloudBQ.ValueSaver, 0, len(ents))
	// This conversion right here, in a perfect world, would not be necessary.
	// "Next" should just return an array of valuesavers, but that is a problem for another day.
	for _, ent := range ents {
		valueSavers = append(valueSavers, ent.ConvertToValueSaver())
	}
	f := a.bq.getInserter("entities", "actions")
	return errors.Annotate(f(ctx, valueSavers), "insert batch").Err()
}

// insertObservationBatch inserts a batch of observations into BigQuery.
func (a *actionRangePersister) insertObservationBatch(ctx context.Context, ents []*ObservationEntity) error {
	if len(ents) == 0 {
		return nil
	}
	valueSavers := make([]cloudBQ.ValueSaver, 0, len(ents))
	for _, ent := range ents {
		valueSavers = append(valueSavers, ent.ConvertToValueSaver())
	}
	f := a.bq.getInserter("entities", "observations")
	return errors.Annotate(f(ctx, valueSavers), "insert batch").Err()
}

// persistActions persists all the actions corresponding to our attached query to bigquery.
func (a *actionRangePersister) persistActions(ctx context.Context) error {
	for a.actionNameRangeQuery.Token != stopToken {
		batch, ad, err := a.actionNameRangeQuery.Next(ctx, int32(a.getStride()))
		if err != nil {
			return errors.Annotate(err, "persist actions").Err()
		}

		a.ancillaryData.updateWith(&ad)
		a.tally += len(batch)

		// TODO(b/248629691): A batch length of zero signals the successful end of the offload attempt.
		//                    Replace this with a better API for next.
		if len(batch) == 0 {
			return nil
		}

		if err := a.insertBatch(ctx, batch); err != nil {
			return err
		}
	}
	return nil
}

// persistObservations persists all of our observations associated with the actions found in `persistActions` to bigquery.
func (a *actionRangePersister) persistObservations(ctx context.Context) (int, error) {
	tally := 0
	var hopper []*ObservationEntity
	query := datastore.NewQuery(ObservationKind).
		Gte("action_id", a.ancillaryData.SmallestID).
		Lte("action_id", a.ancillaryData.BiggestID)
	rErr := datastore.Run(ctx, query, func(o *ObservationEntity) error {
		tally++
		hopper = append(hopper, o)
		if len(hopper) >= a.getStride() {
			if err := a.insertObservationBatch(ctx, hopper); err != nil {
				return errors.Annotate(err, "offloading records").Err()
			}
			hopper = nil
		}
		return nil
	})
	if rErr != nil {
		return 0, errors.Annotate(rErr, "persisting observations").Err()
	}
	return tally, a.insertObservationBatch(ctx, hopper)
}
