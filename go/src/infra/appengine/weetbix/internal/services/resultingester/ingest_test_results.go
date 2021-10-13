// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resultingester

import (
	"context"
	"fmt"
	"regexp"

	"google.golang.org/protobuf/proto"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/resultdb/pbutil"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/tq"

	"infra/appengine/weetbix/internal/analysis"
	"infra/appengine/weetbix/internal/analysis/clusteredfailures"
	"infra/appengine/weetbix/internal/buildbucket"
	"infra/appengine/weetbix/internal/clustering/chunkstore"
	"infra/appengine/weetbix/internal/clustering/ingestion"
	"infra/appengine/weetbix/internal/config"
	"infra/appengine/weetbix/internal/resultdb"
	"infra/appengine/weetbix/internal/tasks/taskspb"
)

const (
	resultIngestionTaskClass = "result-ingestion"
	resultIngestionQueue     = "result-ingestion"
)

// Options configures test result ingestion.
type Options struct {
}

type resultIngester struct {
	clustering *ingestion.Ingester
}

var resultIngestion = tq.RegisterTaskClass(tq.TaskClass{
	ID:        resultIngestionTaskClass,
	Prototype: &taskspb.IngestTestResults{},
	Queue:     resultIngestionQueue,
	Kind:      tq.NonTransactional,
})

// realmProjectRe extracts the LUCI project name from a LUCI Realm.
var realmProjectRe = regexp.MustCompile(`^([a-z0-9\-_]{1,40}):.+$`)

// RegisterTaskClass registers the handler for result ingestion tasks.
func RegisterTaskClass(srv *server.Server) error {
	ctx := srv.Context
	cfg, err := config.Get(ctx)
	if err != nil {
		return err
	}
	chunkStore, err := chunkstore.NewClient(ctx, cfg.ChunkGcsBucket)
	if err != nil {
		return err
	}
	srv.RegisterCleanup(func(ctx context.Context) {
		chunkStore.Close()
	})
	cf, err := clusteredfailures.NewClient(ctx, srv.Options.CloudProject)
	if err != nil {
		return err
	}
	srv.RegisterCleanup(func(ctx context.Context) {
		cf.Close()
	})
	analysis := analysis.NewClusteringHandler(cf)
	ri := &resultIngester{
		clustering: ingestion.New(chunkStore, analysis),
	}
	handler := func(ctx context.Context, payload proto.Message) error {
		task := payload.(*taskspb.IngestTestResults)
		return ri.ingestTestResults(ctx, task)
	}
	resultIngestion.AttachHandler(handler)
	return nil
}

// Schedule enqueues a task to ingest test results from a build.
func Schedule(ctx context.Context, task *taskspb.IngestTestResults) error {
	// Note that currently we don't need to deduplicate tasks, because for
	// Chromium use case Weetbix only ingest test results of the try builds that
	// contribute to CL submission, so each build should be processed only once.
	// This may not be true in ChromeOS use case where Weetbix ingests test
	// of all try builds.
	return tq.AddTask(ctx, &tq.Task{
		Title:   fmt.Sprintf("%s-%d", task.Build.Host, task.Build.Id),
		Payload: task,
	})
}

func (i *resultIngester) ingestTestResults(ctx context.Context, payload *taskspb.IngestTestResults) error {
	if err := validateRequest(payload); err != nil {
		return err
	}
	b, err := getBuilderAndResultDBInfo(ctx, payload)
	if err != nil {
		return err
	}

	rdbHost := b.Infra.Resultdb.Hostname
	invName := b.Infra.Resultdb.Invocation
	builder := b.Builder.Builder
	rc, err := resultdb.NewClient(ctx, rdbHost)
	if err != nil {
		return err
	}
	inv, err := rc.GetInvocation(ctx, invName)
	if err != nil {
		return err
	}
	project := projectFromRealm(inv.Realm)
	if project == "" {
		return fmt.Errorf("invocation has invalid realm: %q", inv.Realm)
	}

	tvs, err := rc.QueryTestVariants(ctx, invName)
	if err != nil {
		return err
	}

	// Ingest for variant analysis.
	if err = createOrUpdateAnalyzedTestVariants(ctx, inv.Realm, builder, tvs); err != nil {
		return err
	}

	// Ingest for clustering.
	invID, err := pbutil.ParseInvocationName(invName)
	opts := ingestion.Options{
		Project:          project,
		RootInvocationID: invID,
		PartitionTime:    payload.PartitionTime.AsTime(),
		Realm:            inv.Realm,
	}
	if payload.CvRun != nil {
		opts.CQRunID = payload.CvRun.Id
	}
	if err := i.clustering.Ingest(ctx, opts, tvs); err != nil {
		return errors.Annotate(err, "ingesting for clustering").Err()
	}
	return nil
}

func validateRequest(payload *taskspb.IngestTestResults) error {
	if payload.PartitionTime == nil {
		return errors.New("partition time must be specified")
	}
	return nil
}

func projectFromRealm(realm string) string {
	match := realmProjectRe.FindStringSubmatch(realm)
	if match != nil {
		return match[1]
	}
	return ""
}

func getBuilderAndResultDBInfo(ctx context.Context, payload *taskspb.IngestTestResults) (*bbpb.Build, error) {
	bbHost := payload.Build.Host
	bId := payload.Build.Id
	bc, err := buildbucket.NewClient(ctx, bbHost)
	if err != nil {
		return nil, err
	}
	b, err := bc.GetBuildWithBuilderAndRDBInfo(ctx, bId)
	switch {
	case err != nil:
		return nil, err
	case b.GetInfra().GetResultdb() == nil || b.Infra.Resultdb.GetInvocation() == "":
		return nil, errors.Reason("build %s-%d not have ResultDB invocation", bbHost, bId).Err()
	}
	return b, nil
}
