package analyzer

// Bigqyery-based build analyzer.

import (
	"fmt"
	"time"
	"infra/monitoring/messages"
	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
	"go.chromium.org/gae/service/info"
	"google.golang.org/api/iterator"
	"go.chromium.org/luci/common/logging"
)

const failuresQuery = `
SELECT
  MIN(t.end_time) as StartTime,
	t.step_name as StepName,
  t.project as Project,
  t.bucket as Bucket,
  t.builder AS Builder,
  MIN(t.build_number) as BuildBegin,
  MAX(s.number) as BuildEnd,
  MAX(t.previous_position) AS RangeBegin,
  MAX(t.position) AS RangEend
FROM
  `+"`sheriff-o-matic.events.step_status_transitions_chromium`" + ` t
JOIN
  `+ "`sheriff-o-matic.events.failing_steps_chromium`" + ` s
ON
  s.project = t.project
  AND s.bucket = t.bucket
  AND s.builder = t.builder
  AND s.step_name = t.step_name
where
  s.step_status = "FAILURE"
  and
  t.previous_status = "SUCCESS"
  and
  t.step_status = "FAILURE"
group by 2, 3, 4, 5
order by 1, 3, 4
LIMIT
  1000
`

type failureRow struct {
	StepName string
	Builder string
	Bucket string
	Project string
	BuildBegin int64
	BuildEnd int64
	RangeBegin int
	RangeEnd int
	StartTime time.Time
}

func GetBigQueryAlerts(ctx context.Context) ([]messages.AlertedBuilder, error) {
	appID := info.AppID(ctx)
	if appID == "None" {
		appID = "sheriff-o-matic"
	}
	logging.Infof(ctx, "appID: %q", appID)
	logging.Infof(ctx, "query: %q", failuresQuery)
	ctx, _ = context.WithTimeout(ctx, 10*time.Minute)
	client, err := bigquery.NewClient(ctx, appID)
	if err != nil {
    return nil, err
	}
	q := client.Query(failuresQuery)
	it, err := q.Read(ctx)
	if err != nil {
    return nil, err
	}
	ret := []messages.AlertedBuilder{}
	for {
		var r failureRow
		err := it.Next(&r)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		logging.Infof(ctx, "row: %#v", r)
		ab := messages.AlertedBuilder{
			Project: "chromium",
			Bucket: "ci",
			Name: r.Builder,
			FirstFailure: int64(r.BuildBegin),
			LatestFailure: int64(r.BuildEnd),
			URL:     fmt.Sprintf("https://ci.chromium.org/p/%s/builders/%s/%s", r.Project, r.Bucket, r.Builder),
			LatestPassingRev: &messages.RevisionSummary{
				Position: r.RangeBegin,
			},
			FirstFailingRev: &messages.RevisionSummary{
				Position: r.RangeEnd,
			},
		}
		ret = append(ret, ab)
	}
	return ret, nil
}
