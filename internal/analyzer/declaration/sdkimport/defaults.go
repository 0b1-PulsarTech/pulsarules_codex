package sdkimport

func defaultModules() []string {
	return []string{
		"go.opentelemetry.io/otel", "github.com/prometheus/client_golang",
		"github.com/VictoriaMetrics/metrics", "github.com/getsentry/sentry-go",
		"github.com/DataDog/dd-trace-go", "github.com/DataDog/datadog-go",
		"gopkg.in/DataDog/dd-trace-go.v1", "github.com/newrelic/go-agent",
		"github.com/opentracing/opentracing-go", "go.opencensus.io",
		"github.com/hashicorp/go-metrics", "github.com/armon/go-metrics",
		"github.com/posthog/posthog-go",
		"opentelemetry", "prometheus_client", "sentry_sdk", "ddtrace", "datadog", "statsd",
		"newrelic", "elasticapm", "logfire", "posthog",
		"@opentelemetry", "@effect/opentelemetry", "prom-client", "@sentry", "dd-trace",
		"@datadog", "hot-shots", "posthog-js", "posthog-node", "firebase/analytics",
		"@firebase/analytics", "applicationinsights",
		"package:opentelemetry", "package:opentelemetry_api", "package:sentry",
		"package:sentry_flutter", "package:firebase_crashlytics", "package:firebase_performance",
		"package:firebase_analytics", "package:posthog_flutter", "package:datadog_flutter_plugin",
	}
}

func defaultWiring() []string {
	return []string{
		"go.opentelemetry.io/otel/attribute", "go.opentelemetry.io/otel/baggage",
		"go.opentelemetry.io/otel/codes", "go.opentelemetry.io/otel/propagation",
		"go.opentelemetry.io/otel/semconv",
		"github.com/prometheus/client_golang/prometheus/promhttp",
		"@sentry/vite-plugin", "@sentry/webpack-plugin", "@sentry/rollup-plugin",
		"@sentry/esbuild-plugin", "@opentelemetry/semantic-conventions",
	}
}

func defaultAdapters() []string {
	words := []string{
		"metric", "telemetry", "trac", "otel", "observability", "monitoring", "instrument", "prom",
		"sentry", "datadog", "analytics", "posthog", "crashlytics",
	}
	const globsPerWord = 2
	globs := make([]string, 0, globsPerWord*len(words))
	for _, word := range words {
		globs = append(globs, "**/*"+word+"*/**", "**/*"+word+"*")
	}
	return append(
		globs, "**/bootstrap/**", "**/cmd/**", "**/main.*", "**/entry.*", "**/*.config.*",
	)
}
