package sdkimport

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	const (
		goSpans = "package orders\n\nimport (\n\t\"context\"\n\n" +
			"\t\"go.opentelemetry.io/otel\"\n\t\"go.opentelemetry.io/otel/trace\"\n)\n"
		goMain = "package main\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n"
		goHTTP = "package handler\n\nimport " +
			"\"github.com/prometheus/client_golang/prometheus/promhttp\"\n"
		goWrap = "package store\n\nimport " +
			"\"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp\"\n"
		goCarrier = "package jobs\n\nimport \"go.opentelemetry.io/otel/propagation\"\n"
	)
	testCases := []struct {
		name, path, content string
		want                []string
	}{
		{
			"go use case",
			"internal/orders/place.go",
			goSpans,
			[]string{"internal/orders/place.go:6"},
		},
		{"go adapter directory", "internal/infra/metrics/prommeter/meter.go", goSpans, nil},
		{"go adapter file", "internal/infra/tracing.go", goSpans, nil},
		{"go main package", "tools/run/run.go", goMain, nil},
		{"go bootstrap", "apps/api/bootstrap/middlewares.go", goSpans, nil},
		{"go metrics endpoint", "internal/handler/system.go", goHTTP, nil},
		{"go wrapped transport", "internal/store/db.go", goWrap, nil},
		{"go context carrier", "internal/jobs/attributes.go", goCarrier, nil},
		{"go test file", "internal/orders/place_test.go", goSpans, nil},
		{"go test support", "tests/seed/a.go", goSpans, nil},
		{
			"go posthog",
			"internal/orders/events.go",
			"package orders\n\nimport \"github.com/posthog/posthog-go\"\n",
			[]string{"internal/orders/events.go:3"},
		},
		{
			"python service",
			"src/orders/place.py",
			"import os\nfrom opentelemetry import trace\n",
			[]string{"src/orders/place.py:2"},
		},
		{"python look-alike", "src/orders/place.py", "import statsdata\nimport datadogs\n", nil},
		{"python adapter", "src/services/otel_config.py", "from opentelemetry import trace\n", nil},
		{
			"python posthog",
			"src/orders/events.py",
			"import posthog\n",
			[]string{"src/orders/events.py:1"},
		},
		{
			"typescript screen",
			"src/pages/error.tsx",
			"import * as Sentry from \"@sentry/solid\";\nSentry.captureException(1);\n",
			[]string{"src/pages/error.tsx:1"},
		},
		{"typescript entry", "src/entry.tsx", "import * as Sentry from \"@sentry/solid\";\n", nil},
		{
			"typescript type",
			"src/pages/error.tsx",
			"import type { PostHog } from \"posthog-node\";\n",
			nil,
		},
		{
			"build plugin",
			"tools/bundle.ts",
			"import { sentryVitePlugin } from \"@sentry/vite-plugin\";\n",
			nil,
		},
		{
			"firebase analytics",
			"src/pages/error.tsx",
			"import { getAnalytics } from \"firebase/analytics\";\ngetAnalytics(app);\n",
			[]string{"src/pages/error.tsx:1"},
		},
		{
			"firebase scoped analytics",
			"src/pages/error.tsx",
			"import { getAnalytics } from \"@firebase/analytics\";\ngetAnalytics(app);\n",
			[]string{"src/pages/error.tsx:1"},
		},
		{
			"firebase app is not analytics",
			"src/pages/error.tsx",
			"import firebase from \"firebase/app\";\n",
			nil,
		},
		{
			"svelte page",
			"src/routes/+page.svelte",
			"<script lang=\"ts\">\n  import posthog from \"posthog-js\";\n</script>\n",
			[]string{"src/routes/+page.svelte:2"},
		},
		{
			"javascript posthog",
			"src/orders/client.js",
			"import posthog from \"posthog-js\";\n",
			[]string{"src/orders/client.js:1"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = "import 'package:sentry/sentry.dart';\n\nvoid run() {}\n"
	ctx := dartfixture.Context(t, map[string]string{
		"lib/src/orders/place.dart": source, "lib/src/telemetry/sentry_monitor.dart": source,
	})
	want := []string{"lib/src/orders/place.dart:1"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_DartSDKs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, path, content string
		want                []string
	}{
		{
			"posthog flutter",
			"lib/src/orders/events.dart",
			"import 'package:posthog_flutter/posthog_flutter.dart';\n\nvoid run() {}\n",
			[]string{"lib/src/orders/events.dart:1"},
		},
		{
			"firebase core is not analytics",
			"lib/src/orders/events.dart",
			"import 'package:firebase_core/firebase_core.dart';\n\nvoid run() {}\n",
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := dartfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_ConfiguredAdapters(t *testing.T) {
	t.Parallel()

	const source = "package a\n\nimport \"go.opentelemetry.io/otel\"\n"
	ctx := langfixture.Context(t, map[string]string{
		"internal/probe/a.go": source, "internal/orders/a.go": source,
	})
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{"adapters": []string{"internal/probe/**"}}},
	}}
	want := []string{"internal/orders/a.go:3"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_Reminder(t *testing.T) {
	t.Parallel()

	const source = "package orders\n\nimport \"go.opentelemetry.io/otel\"\n"
	ctx := langfixture.Context(t, map[string]string{"internal/orders/place.go": source})
	got := NewAnalyzer().Analyze(ctx)
	if len(got) != 1 {
		t.Fatalf("Analyze() = %v, want one reminder", got)
	}
	want := finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityReminder,
		Category:   finding.CatAST,
		File:       "internal/orders/place.go",
		Line:       3,
		Message:    "\"go.opentelemetry.io/otel\" is imported outside the adapter that implements the port",
		Suggestion: "declare a small port here, move the SDK call to the adapter and inject it at startup",
		IsReminder: true,
	}
	if got[0] != want {
		t.Fatalf("Analyze() = %+v, want %+v", got[0], want)
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != ID {
		t.Fatalf("Describe().ID = %q, want %q", got.ID, ID)
	}
	if got.Rule != "instrumentation-port" || got.Severity != "reminder" {
		t.Fatalf("Describe() = %+v, want reminder in instrumentation-port", got)
	}
}
