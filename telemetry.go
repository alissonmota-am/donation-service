package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// telemetryEnabled indica se o envio ao OpenTelemetry Collector esta ativo.
var telemetryEnabled bool

// flushTelemetry envia os logs, metricas e spans pendentes. Fica sem efeito
// quando a telemetria nao esta ativa.
var flushTelemetry = func(context.Context) error { return nil }

// setupTelemetry define o slog como logger padrao e configura logs, metricas e
// traces. Os logs sempre vao para o stderr; quando OTEL_EXPORTER_OTLP_ENDPOINT
// esta definida, os tres sinais tambem sao enviados ao OpenTelemetry Collector
// (OTLP/HTTP). O nome do servico e os atributos do recurso vem de
// OTEL_SERVICE_NAME e OTEL_RESOURCE_ATTRIBUTES.
func setupTelemetry() {
	stderr := slog.NewTextHandler(os.Stderr, nil)
	slog.SetDefault(slog.New(stderr))

	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return
	}

	ctx := context.Background()
	res, err := resource.New(ctx, resource.WithFromEnv(), resource.WithTelemetrySDK())
	if err != nil {
		slog.Warn("Nao foi possivel ler os atributos do recurso OpenTelemetry", "erro", err)
		res = resource.Default()
	}

	logExporter, err := otlploghttp.New(ctx)
	if err != nil {
		slog.Warn("Nao foi possivel ativar a telemetria OpenTelemetry", "erro", err)
		return
	}
	traceExporter, err := otlptracehttp.New(ctx)
	if err != nil {
		slog.Warn("Nao foi possivel ativar a telemetria OpenTelemetry", "erro", err)
		return
	}
	metricExporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		slog.Warn("Nao foi possivel ativar a telemetria OpenTelemetry", "erro", err)
		return
	}

	loggerProvider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
	)
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(traceExporter),
	)
	// Metricas enviadas a cada 60 s (padrao)
	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
	)

	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	flushTelemetry = func(ctx context.Context) error {
		return errors.Join(tracerProvider.Shutdown(ctx), meterProvider.Shutdown(ctx), loggerProvider.Shutdown(ctx))
	}
	telemetryEnabled = true

	otelLogs := otelslog.NewHandler("donation-service", otelslog.WithLoggerProvider(loggerProvider))
	slog.SetDefault(slog.New(multiHandler{stderr, otelLogs}))
	slog.Info("Telemetria OpenTelemetry ativada (logs, metricas e traces).")
}

// instrumentHandler cria um span e registra as metricas HTTP de cada requisicao.
// O /health fica de fora: os probes do Kubernetes o chamam a cada poucos
// segundos e so gerariam ruido.
func instrumentHandler(h http.Handler) http.Handler {
	if !telemetryEnabled {
		return h
	}
	return otelhttp.NewHandler(h, "donation-service",
		otelhttp.WithFilter(func(r *http.Request) bool { return r.URL.Path != "/health" }),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}),
	)
}

// fatal registra o erro, envia a telemetria pendente e encerra o processo. Sem o
// envio, o ultimo log (o motivo da queda) se perderia.
func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = flushTelemetry(ctx)
	os.Exit(1)
}

// multiHandler entrega cada registro a todos os handlers (o Go 1.21 nao tem um).
type multiHandler []slog.Handler

func (m multiHandler) Enabled(ctx context.Context, l slog.Level) bool {
	for _, h := range m {
		if h.Enabled(ctx, l) {
			return true
		}
	}
	return false
}

func (m multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var first error
	for _, h := range m {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (m multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make(multiHandler, len(m))
	for i, h := range m {
		out[i] = h.WithAttrs(attrs)
	}
	return out
}

func (m multiHandler) WithGroup(name string) slog.Handler {
	out := make(multiHandler, len(m))
	for i, h := range m {
		out[i] = h.WithGroup(name)
	}
	return out
}
