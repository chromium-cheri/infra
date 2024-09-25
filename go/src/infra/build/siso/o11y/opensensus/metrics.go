package opensensus

import (
	"context"
	"os"
	"time"

	"contrib.go.opencensus.io/exporter/stackdriver"
	"github.com/google/uuid"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/oauth"
	"google.golang.org/grpc/status"

	"infra/build/siso/o11y/clog"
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
	// MetricNamespace is the namespace of the exported metrics.
	namespace string
	// version is the current version of Siso.
	version string
	// recorder is responsible for recording metrics.
	recorder *stackDriverRecorder
	// ts is a token source to use for authenticating to the monitoring service.
	ts *oauth.TokenSource
	// ctx is the context of Exporter.
	ctx context.Context
}

// NewExporter returns a new Cloud monitoring metrics exporter.
func NewExporter(ctx context.Context, project, prefix, namespace, version string, ts *oauth.TokenSource) (*Exporter, error) {
	e := &Exporter{
		project:   project,
		prefix:    prefix,
		namespace: namespace,
		version:   version,
		recorder:  &stackDriverRecorder{},
		ts:        ts,
		ctx:       ctx,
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
func (e *Exporter) MonitoredResource() (resType string, labels map[string]string) {
	hn, err := os.Hostname()
	if err != nil || hn == "" {
		clog.Warningf(e.ctx, "failed to get hostname: %v", err)
		hn = "unknown-" + uuid.New().String()
	}
	return "generic_node", map[string]string{
		"project_id": e.project,
		"namespace":  e.namespace,
		// TODO: Add location
		// "location":   defaultZone,
		"node_id": hn,
	}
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
