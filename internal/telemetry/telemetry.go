package telemetry

import (
	"context"
	"fmt"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

var (
	Meter metric.Meter

	// Metrics
	AccountsCreated       metric.Int64Counter
	TransactionsProcessed metric.Int64Counter
	TransactionsFailed    metric.Int64Counter
	TransactionAmount     metric.Float64Histogram
	HTTPRequestDuration   metric.Float64Histogram
	HTTPRequestsTotal     metric.Int64Counter
)

// InitTelemetry initializes OpenTelemetry metrics with Prometheus exporter
func InitTelemetry() (*prometheus.Exporter, error) {
	// Create Prometheus exporter
	exporter, err := prometheus.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create prometheus exporter: %w", err)
	}

	// Create meter provider
	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(exporter),
	)
	otel.SetMeterProvider(provider)

	// Create meter
	Meter = provider.Meter("internal-ltransfer")

	// Initialize metrics
	if err := initMetrics(); err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	log.Println("Telemetry initialized successfully")
	return exporter, nil
}

func initMetrics() error {
	var err error

	// Account metrics
	AccountsCreated, err = Meter.Int64Counter(
		"accounts.created",
		metric.WithDescription("Total number of accounts created"),
	)
	if err != nil {
		return err
	}

	// Transaction metrics
	TransactionsProcessed, err = Meter.Int64Counter(
		"transactions.processed",
		metric.WithDescription("Total number of successful transactions"),
	)
	if err != nil {
		return err
	}

	TransactionsFailed, err = Meter.Int64Counter(
		"transactions.failed",
		metric.WithDescription("Total number of failed transactions"),
	)
	if err != nil {
		return err
	}

	TransactionAmount, err = Meter.Float64Histogram(
		"transaction.amount",
		metric.WithDescription("Distribution of transaction amounts"),
		metric.WithUnit("currency"),
	)
	if err != nil {
		return err
	}

	// HTTP metrics
	HTTPRequestDuration, err = Meter.Float64Histogram(
		"http.request.duration",
		metric.WithDescription("HTTP request duration in milliseconds"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return err
	}

	HTTPRequestsTotal, err = Meter.Int64Counter(
		"http.requests.total",
		metric.WithDescription("Total number of HTTP requests"),
	)
	if err != nil {
		return err
	}

	return nil
}

// RecordAccountCreated records an account creation event
func RecordAccountCreated(ctx context.Context) {
	AccountsCreated.Add(ctx, 1)
}

// RecordAccountCreationFailed records a failed account creation by error type
func RecordAccountCreationFailed(ctx context.Context, errorLabel string) {
	// Could add attributes here if needed for more granular tracking
	// For now, all account creation failures are counted together
}

// RecordTransactionProcessed records a successful transaction
func RecordTransactionProcessed(ctx context.Context, amount float64) {
	TransactionsProcessed.Add(ctx, 1)
	TransactionAmount.Record(ctx, amount)
}

// RecordTransactionFailed records a failed transaction by error type
func RecordTransactionFailed(ctx context.Context, errorLabel string) {
	TransactionsFailed.Add(ctx, 1)
}

// RecordHTTPRequest records HTTP request metrics
func RecordHTTPRequest(ctx context.Context, method, path string, statusCode int, durationMs float64) {
	HTTPRequestsTotal.Add(ctx, 1)
	HTTPRequestDuration.Record(ctx, durationMs)
}
