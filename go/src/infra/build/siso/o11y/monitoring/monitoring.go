package monitoring

import (
	"context"
	"os"
	"time"

	"contrib.go.opencensus.io/exporter/stackdriver"
	"github.com/google/uuid"
	"go.opencensus.io/stats"
	"go.opencensus.io/stats/view"
	"go.opencensus.io/tag"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/build/siso/o11y/clog"
)

var (
	osFamilyKey       = tag.MustNewKey("os_family")
	versionKey        = tag.MustNewKey("reclient_version")
	labelsKey         = tag.MustNewKey("action_labels")
	statusKey         = tag.MustNewKey("status")
	remoteStatusKey   = tag.MustNewKey("remote_status")
	exitCodeKey       = tag.MustNewKey("exit_code")
	remoteExitCodeKey = tag.MustNewKey("remote_exit_code")
	remoteDisabledKey = tag.MustNewKey("remote_disabled")

	// ActionCount is a metric for tracking the number of actions in reproxy.
	ActionCount = stats.Int64("rbe/action/count", "Number of actions processed by reproxy", stats.UnitDimensionless)
	// ActionLatency is a metric for tracking the e2e latency of an action in reproxy.
	ActionLatency = stats.Float64("rbe/action/latency", "Time spent processing an action e2e in reproxy", stats.UnitMilliseconds)
	// BuildCacheHitRatio is a metric of the ratio of cache hits in a build.
	BuildCacheHitRatio = stats.Float64("rbe/build/cache_hit_ratio", "Ratio of cache hits in a build", stats.UnitDimensionless)
	// BuildLatency is a metric for tracking the e2e latency of a build in reproxy.
	BuildLatency = stats.Float64("rbe/build/latency", "Time spent between reproxy receiving the first and last actions of the build", stats.UnitSeconds)
	// BuildCount is a metric for tracking the number of builds.
	BuildCount = stats.Int64("rbe/build/count", "Counter for builds", stats.UnitDimensionless)
)

//	type recorder interface {
//		initialize(o stackdriver.Options) error
//		close()
//		tagsContext(ctx context.Context, labels map[tag.Key]string) context.Context
//		recordWithTags(ctx context.Context, labels map[tag.Key]string, val stats.Measurement)
//	}

// Exporter is a type used to construct a monitored resource.
type Exporter struct {
	// project is the name of the project to export metrics to.
	project string
	// prefix is the prefix of the exported metrics.
	prefix string
	// version is the current version of Siso.
	version string
	// recorder is responsible for recording metrics.
	recorder *stackDriverRecorder
	// ts is a token source to use for authenticating to the monitoring service.
	ts oauth2.TokenSource
	// ctx is the context of Exporter.
	ctx context.Context
}

// NewExporter returns a new Cloud monitoring metrics exporter.
func NewExporter(ctx context.Context, project, prefix, version string, ts oauth2.TokenSource) (*Exporter, error) {
	e := &Exporter{
		project:  project,
		prefix:   prefix,
		version:  version,
		recorder: &stackDriverRecorder{},
		ts:       ts,
		ctx:      ctx,
	}
	if err := e.initCloudMonitoring(ctx); err != nil {
		return nil, err
	}
	return e, nil
}

// initCloudMonitoring creates a new metrics exporter and starts it.
func (e *Exporter) initCloudMonitoring(ctx context.Context) error {
	opts := stackdriver.Options{
		ProjectID: e.project,
		OnError: func(err error) {
			switch status.Code(err) {
			case codes.Unavailable:
				clog.Warningf(ctx, "failed to export to Stackdriver: %v", err)
			default:
				clog.Errorf(ctx, "failed to export to Stackdriver: %v %v", status.Code(err), err)
			}
		},
		MetricPrefix:            e.prefix,
		ReportingInterval:       time.Minute,
		MonitoredResource:       e,
		DefaultMonitoringLabels: &stackdriver.Labels{},
	}
	if e.ts != nil {
		clientOpt := option.WithTokenSource(e.ts)
		opts.MonitoringClientOptions = []option.ClientOption{clientOpt}
		opts.TraceClientOptions = []option.ClientOption{clientOpt}
	}
	// TODO: Get rid of "recorder" layer.
	err := e.recorder.initialize(opts)
	return err
}

// MonitoredResource returns resource type and resource labels for the build.
// It implements https://pkg.go.dev/contrib.go.opencensus.io/exporter/stackdriver/monitoredresource#Interface
// See also https://cloud.google.com/monitoring/api/resources#tag_generic_node
func (e *Exporter) MonitoredResource() (resType string, labels map[string]string) {
	hn, err := os.Hostname()
	if err != nil || hn == "" {
		clog.Warningf(e.ctx, "failed to get hostname: %v", err)
		hn = "unknown-" + uuid.New().String()
	}
	return "generic_node", map[string]string{
		"project_id": e.project,
		// TODO: Add location and namespace
		// "namespace":  "",
		// "location":   "",
		"node_id": hn,
	}
}

// SetupViews sets up monitoring views. This can only be run once.
func SetupViews() error {
	keys := make([]tag.Key, 0)
	views := []*view.View{
		{
			Measure:     ActionLatency,
			TagKeys:     append(keys, labelsKey, osFamilyKey, versionKey, statusKey, remoteStatusKey, exitCodeKey, remoteExitCodeKey, remoteDisabledKey),
			Aggregation: view.Distribution(1, 2, 3, 4, 5, 6, 8, 10, 13, 16, 20, 25, 30, 40, 50, 65, 80, 100, 130, 160, 200, 250, 300, 400, 500, 650, 800, 1000, 2000, 5000, 10000, 20000, 50000, 100000, 200000, 500000),
		},
		{
			Measure:     ActionCount,
			TagKeys:     append(keys, labelsKey, osFamilyKey, versionKey, statusKey, remoteStatusKey, exitCodeKey, remoteExitCodeKey, remoteDisabledKey),
			Aggregation: view.Sum(),
		},
		{
			Measure:     BuildCacheHitRatio,
			TagKeys:     append(keys, osFamilyKey, versionKey, remoteDisabledKey),
			Aggregation: view.Distribution(0.05, 0.1, 0.15, 0.20, 0.25, 0.3, 0.35, 0.4, 0.45, 0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1),
		},
		{
			Measure:     BuildLatency,
			TagKeys:     append(keys, osFamilyKey, versionKey, remoteDisabledKey),
			Aggregation: view.Distribution(1, 10, 60, 120, 300, 600, 1200, 2400, 3000, 3600, 4200, 4800, 5400, 6000, 6600, 7200, 9000, 10800, 12600, 14400),
		},
		{
			Measure:     BuildCount,
			TagKeys:     append(keys, osFamilyKey, versionKey, statusKey, remoteDisabledKey),
			Aggregation: view.Sum(),
		},
	}
	return view.Register(views...)
}

type stackDriverRecorder struct {
	e *stackdriver.Exporter
}

func (s *stackDriverRecorder) initialize(o stackdriver.Options) error {
	var err error
	s.e, err = stackdriver.NewExporter(o)
	if err != nil {
		return err
	}
	return s.e.StartMetricsExporter()
}
