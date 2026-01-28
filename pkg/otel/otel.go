package otelsetup

import (
	"context"
	"log"

	// TRACES
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	// LOGS (Correct imports)
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"

	// METRICS
	metricexp "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func InitTelemetry() func() {
	ctx := context.Background()

	// ------------------------------------------------
	// 1️⃣ TRACING EXPORTER
	// ------------------------------------------------
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithInsecure(),
		otlptracehttp.WithEndpoint("localhost:4318"),
	)
	if err != nil {
		log.Fatalf("Trace exporter creation failed: %v", err)
	}

	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("goapp-service"),
		)),
	)
	otel.SetTracerProvider(traceProvider)

	// ------------------------------------------------
	// 2️⃣ LOGGING EXPORTER (Correct version)
	// ------------------------------------------------
	logExporter, err := otlploghttp.New(ctx,
		otlploghttp.WithEndpoint("localhost:4318"),
		otlploghttp.WithInsecure(),
	)
	if err != nil {
		log.Fatalf("Log exporter creation failed: %v", err)
	}

	logProvider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(
			sdklog.NewBatchProcessor(logExporter),
		),
	)

	// ------------------------------------------------
	// 3️⃣ METRICS EXPORTER
	// ------------------------------------------------
	metricExporter, err := metricexp.New(ctx,
		metricexp.WithEndpoint("localhost:4318"),
		metricexp.WithInsecure(),
	)
	if err != nil {
		log.Fatalf("Metric exporter creation failed: %v", err)
	}

	metricProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
		sdkmetric.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("goapp-service"),
		)),
	)
	otel.SetMeterProvider(metricProvider)

	log.Println("🔥 OTEL Initialized (Traces + Logs + Metrics)")

	// ------------------------------------------------
	// Cleanup function
	// ------------------------------------------------
	return func() {
		traceProvider.Shutdown(ctx)
		logProvider.Shutdown(ctx)
		metricProvider.Shutdown(ctx)
	}
}
