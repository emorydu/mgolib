package tracing

import (
	"github.com/emorydu/mgolib/pkg/otel/tracing"

	"go.opentelemetry.io/otel/trace"
)

var MessagingTracer trace.Tracer

func init() {
	MessagingTracer = tracing.NewAppTracer(
		"github.com/emorydu/mgolib/pkg/messaging",
	) // instrumentation name
}
