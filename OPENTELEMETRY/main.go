package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var (
	tracer        = otel.Tracer("microservice-billing-tracer")
	meter         = otel.Meter("microservice-billing-meter")
	requestCounter metric.Int64Counter
)

// initTracer mengatur eksportir agar trace/span dicetak ke terminal (stdout)
func initTracer() (*sdktrace.TracerProvider, error) {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}

// initMeter mengatur eksportir metrik agar data diukur dan dicetak ke terminal
func initMeter() (*sdkmetric.MeterProvider, error) {
	exporter, err := stdoutmetric.New()
	if err != nil {
		return nil, err
	}
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter, sdkmetric.WithInterval(5*time.Second))),
	)
	otel.SetMeterProvider(mp)
	return mp, nil
}

func main() {
	fmt.Println("=== PRAKTIKUM 12: OPENTELEMETRY (OTEL) COMPLEX IMPLEMENTATION ===")
	
	// 1. Inisialisasi OpenTelemetry Tracer & Meter
	tp, err := initTracer()
	if err != nil {
		log.Fatalf("Gagal inisialisasi Tracer: %v", err)
	}
	defer func() { _ = tp.Shutdown(context.Background()) }()

	mp, err := initMeter()
	if err != nil {
		log.Fatalf("Gagal inisialisasi Meter: %v", err)
	}
	defer func() { _ = mp.Shutdown(context.Background()) }()

	// 2. Registrasi Metric Counter Khusus
	requestCounter, _ = meter.Int64Counter(
		"billing_api_requests_total",
		metric.WithDescription("Jumlah total request yang masuk ke API Billing"),
	)

	// 3. Routing dengan Middleware OtelHTTP (Otomatis mendeteksi HTTP Trace)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/billing/process", billingHandler)
	handler := otelhttp.NewHandler(mux, "BillingService")

	fmt.Println("🚀 Server Billing (Otel Enabled) berjalan di port 8081...")
	fmt.Println("Akses URL untuk mengetes: http://localhost:8081/api/billing/process")
	log.Fatal(http.ListenAndServe(":8081", handler))
}

// billingHandler adalah logika utama yang memiliki proses kompleks
func billingHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	// Increment metrik hitungan
	requestCounter.Add(ctx, 1)

	// Membuat Custom Parent Span
	ctx, span := tracer.Start(ctx, "BillingTransaction")
	defer span.End()

	span.SetAttributes(attribute.String("transaction.id", fmt.Sprintf("TX-%d", rand.Intn(10000))))

	// Sub-proses 1: Simulasi Validasi User
	validateUser(ctx)

	// Sub-proses 2: Simulasi Kalkulasi Database
	err := calculateDatabase(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(2, "Error saat kalkulasi database") // Code 2 = Error
		http.Error(w, "Gagal memproses billing", http.StatusInternalServerError)
		return
	}

	span.SetStatus(1, "Berhasil diproses") // Code 1 = Ok
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Billing berhasil diproses dan dikirim ke sistem observabilitas (Otel)!"))
}

func validateUser(ctx context.Context) {
	_, span := tracer.Start(ctx, "ValidateUser")
	defer span.End()

	// Simulasi pemrosesan
	time.Sleep(50 * time.Millisecond)
	span.SetAttributes(attribute.String("user.status", "VERIFIED"))
}

func calculateDatabase(ctx context.Context) error {
	_, span := tracer.Start(ctx, "CalculateDatabaseQuery")
	defer span.End()

	// Simulasi kueri berat ke Database
	time.Sleep(150 * time.Millisecond)
	
	// Menambahkan event ke dalam span (Log di dalam Trace)
	span.AddEvent("Mengambil data dari tabel faktur", trace.WithAttributes(
		attribute.Int("rows.fetched", 450),
	))

	return nil
}
