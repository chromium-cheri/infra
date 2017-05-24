package app

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"
	"github.com/luci/luci-go/common/data/rand/mathrand"

	"infra/appengine/luci-migration/analysis"
	"infra/appengine/luci-migration/storage"
	"infra/appengine/luci-migration/config"
)

// cronAnalyzeBuilders enqueue a push task for each non-migrated builder.
func cronAnalyzeBuilders(c *router.Context) error {
	var builders []*storage.Builder
	q := datastore.NewQuery(storage.BuilderKind).
		Lt("Migration.Status", storage.StatusMigrated)
	if err := datastore.GetAll(c.Context, q, &builders); err != nil {
		return err
	}

	tasks := make([]*taskqueue.Task, len(builders))
	for i, b := range builders {
		values := url.Values{}
		values.Set("builder", b.ID.String())
		tasks[i] = taskqueue.NewPOSTTask("/internal/task/analyze-builder/" + b.ID.String(), values)
		tasks[i].Delay = time.Duration(mathrand.Int(c.Context) % 30) * time.Minute
		tasks[i].RetryCount = 2
	}
	if err := taskqueue.Add(c.Context, "analyze-builders", tasks...); err != nil {
		return err
	}
	logging.Infof(c.Context, "enqueued %d tasks", len(tasks))
	return nil
}

// handleAnalyzeBuilder runs analysis for one builder and persists results
// to datastore.
func handleAnalyzeBuilder(c *router.Context) error {
	// Standard push task timeout is 10min.
	c.Context, _ = context.WithDeadline(c.Context, clock.Now(c.Context).Add(10*time.Minute))

	builder := &storage.Builder{}
	if idStr := c.Request.FormValue("builder"); builder.ID.Parse(idStr) != nil {
		http.Error(c.Writer, fmt.Sprintf("invalid builder %q", idStr), http.StatusBadRequest)
		return nil
	}

	if err := datastore.Get(c.Context, builder); err != nil {
		if err == datastore.ErrNoSuchEntity {
			http.Error(c.Writer, fmt.Sprintf("builder %q not found", &builder.ID), http.StatusNotFound)
			return nil
		}
		return err
	}

	cfg, err := config.Get(c.Context)
	if err != nil {
		return err
	}
	if cfg.GetAnalysis().GetBuildbucketHostname() == "" {
		return errors.New("buildbucket hostname is not configured")
	}

	transport, err := auth.GetRPCTransport(c.Context, auth.AsSelf)
	if err != nil {
		return errors.Annotate(err).Reason("could not get RPC transport").Err()
	}
	httpClient := &http.Client{Transport: transport}

	tryjobs := analysis.Tryjobs{MinGroups: 100}
	if tryjobs.Buildbucket, err = buildbucket.New(httpClient); err != nil {
		return errors.Annotate(err).Reason("could not create buildbucket client").Err()
	}
	tryjobs.Buildbucket.BasePath = fmt.Sprintf("https://%s/api/buildbucket/v1/", cfg.GetAnalysis().GetBuildbucketHostname())

	logging.Infof(c.Context, "analyzing %q", &builder.ID)
	started := clock.Now(c.Context)
	migration, detailsHTML, err := tryjobs.Analyze(
		c.Context,
		tryjobs.MinGroups *200,
		analysis.BucketBuilder{Bucket: "master." + builder.ID.Master, Builder: builder.ID.Builder},
		analysis.BucketBuilder{Bucket: builder.LUCIBuildbucketBucket, Builder: builder.LUCIBuildbucketBuilder},
	)
	if err != nil {
		return err
	}
	logging.Infof(c.Context, "analysis finshed in %s", clock.Since(c.Context, started))
	logging.Infof(c.Context, "Result: %#v", migration)

	err = datastore.RunInTransaction(c.Context, func(c context.Context) error {
		if err := datastore.Get(c, builder); err != nil {
			return err
		}
		builder.Migration = *migration
		migrationDetilails := &storage.BuilderMigrationDetails{
			Parent:      datastore.KeyForObj(c, builder),
			TrustedHTML: detailsHTML,
		}
		return datastore.Put(c, builder, migrationDetilails)
	}, nil)
	if err != nil {
		return err
	}

	// TODO(nodir): post an update the builder's bug if the new analysis
	// results are sufficiently different from the previous ones.
	return nil
}
