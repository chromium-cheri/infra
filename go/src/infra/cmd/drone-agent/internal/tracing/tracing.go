package tracing

import (
	"context"
	"io"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "infra/cmd/drone-agent"

var Tracer trace.Tracer

// InitTracer initializes the Tracer Provider and registers it globally.
// InitTracer returns a cleanup function.
func InitTracer(exp sdktrace.SpanExporter, version string) func(context.Context) {
	tp := newTracerProvider(exp)
	otel.SetTracerProvider(tp)
	Tracer = tp.Tracer(tracerName, trace.WithInstrumentationVersion(version))
	return func(ctx context.Context) {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Printf("Failed to shutdown tracer provider: %v", err)
		}
	}
}

// NewExporter returns a console exporter.
func NewExporter(w io.Writer) (sdktrace.SpanExporter, error) {
	return stdouttrace.New(
		stdouttrace.WithWriter(w),
		stdouttrace.WithPrettyPrint(),
		stdouttrace.WithoutTimestamps(),
	)
}

// newResource returns a resource describing this application.
// Opentelemetry uses resource to represent the entity instrumented.
func newResource() *resource.Resource {
	r, _ := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("drone-agent"),
			// semconv.ServiceVersionKey.String("v0.1.0"),
		),
	)
	return r
}

func newTracerProvider(exp sdktrace.SpanExporter) *sdktrace.TracerProvider {
	r := newResource()

	return sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(r),
	)
}
