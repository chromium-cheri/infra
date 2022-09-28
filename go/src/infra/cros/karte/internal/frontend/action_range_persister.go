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
//
// The following paremeters are intended to be provided as inputs when creating an actionRangePersister:
//
// startID   -- a structural representation of earliest Karte ID to persist to BigQuery.
// stopID    -- a structural representation of the latest Karte ID to persist to BigQuery.
// bq        -- the client that we use to add ValueSavers to BigQuery tables.
// batchSize -- the maximum number of records to keep in memory when reading records out of datastore and inserting them into BigQuery.
//
// All other records are outputs or intermediate data.
type actionRangePersister struct {
	// inputs
	startID   idserialize.IDInfo
	stopID    idserialize.IDInfo
	bq        bqPersister
	batchSize int
	// data
	actionNameRangeQuery *ActionEntitiesQuery
	ancillaryData        ActionQueryAncillaryData
	tally                int
}

// run gathers up all the observations and actions and persists them.
func (a *actionRangePersister) run(ctx context.Context) (int, error) {
	if a.batchSize <= 0 {
		a.batchSize = defaultBatchSize
	}
	q, err := a.makeQuery()
	if err != nil {
		return 0, errors.Annotate(err, "run").Err()
	}
	ad, tally, err := a.persistActions(ctx, q)
	if err != nil {
		return 0, errors.Annotate(err, "run").Err()
	}
	if _, err := a.persistObservations(ctx, ad); err != nil {
		return 0, errors.Annotate(err, "run").Err()
	}
	return tally, nil
}

// makeQuery makes a query and attaches it to the persister.
func (a *actionRangePersister) makeQuery() (*ActionEntitiesQuery, error) {
	q, err := newActionNameRangeQuery(a.startID, a.stopID)
	if err != nil {
		return nil, errors.Annotate(err, "make query").Err()
	}
	return q, nil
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
func (a *actionRangePersister) persistActions(ctx context.Context, q *ActionEntitiesQuery) (*ActionQueryAncillaryData, int, error) {
	out := &ActionQueryAncillaryData{}
	tally := 0
	for q.Token != stopToken {
		batch, ad, err := q.Next(ctx, int32(a.batchSize))
		if err != nil {
			return nil, 0, errors.Annotate(err, "persist actions").Err()
		}

		out.updateWith(&ad)
		tally += len(batch)

		// TODO(b/248629691): A batch length of zero signals the successful end of the offload attempt.
		//                    Replace this with a better API for next.
		if len(batch) == 0 {
			return out, tally, nil
		}

		if err := a.insertBatch(ctx, batch); err != nil {
			return nil, 0, err
		}
	}
	return out, tally, nil
}

// persistObservations persists all of our observations associated with the actions found in `persistActions` to bigquery.
func (a *actionRangePersister) persistObservations(ctx context.Context, ad *ActionQueryAncillaryData) (int, error) {
	var hopper []*ObservationEntity
	tally := 0
	query := datastore.NewQuery(ObservationKind).
		Gte("action_id", ad.SmallestID).
		Lte("action_id", ad.BiggestID)
	rErr := datastore.Run(ctx, query, func(o *ObservationEntity) error {
		tally++
		hopper = append(hopper, o)
		if len(hopper) >= a.batchSize {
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
