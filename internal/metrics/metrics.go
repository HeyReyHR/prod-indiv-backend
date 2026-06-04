package metrics

import (
	"context"
	"runtime"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

const (
	serviceName = "ab-service"
)

var meter = otel.Meter(serviceName)

var (
	CacheHitTotal   metric.Int64Counter
	CacheNoHitTotal metric.Int64Counter

	// Runtime gauges
	goroutinesActive metric.Int64ObservableGauge
	heapAllocBytes   metric.Int64ObservableGauge
	heapInuseBytes   metric.Int64ObservableGauge
	gcCount          metric.Int64ObservableGauge
	liveObjects      metric.Int64ObservableGauge
	numCPU           metric.Int64ObservableGauge
	cgoCalls         metric.Int64ObservableGauge
)

func InitMetrics() error {
	var err error

	CacheHitTotal, err = meter.Int64Counter(
		"cache_hit_total",
		metric.WithDescription("Total cache hits on decide algorithm"),
	)
	if err != nil {
		return err
	}

	CacheNoHitTotal, err = meter.Int64Counter(
		"cache_no_hit_total",
		metric.WithDescription("Total cache no-hits on decide algorithm"),
	)
	if err != nil {
		return err
	}

	// --- Runtime gauges ---

	goroutinesActive, err = meter.Int64ObservableGauge(
		"runtime_go_goroutines",
		metric.WithDescription("Number of active goroutines"),
		metric.WithUnit("{goroutine}"),
	)
	if err != nil {
		return err
	}

	heapAllocBytes, err = meter.Int64ObservableGauge(
		"runtime_go_mem_heap_alloc_bytes",
		metric.WithDescription("Bytes of allocated heap objects"),
		metric.WithUnit("By"),
	)
	if err != nil {
		return err
	}

	heapInuseBytes, err = meter.Int64ObservableGauge(
		"runtime_go_mem_heap_inuse_bytes",
		metric.WithDescription("Bytes in in-use heap spans"),
		metric.WithUnit("By"),
	)
	if err != nil {
		return err
	}

	gcCount, err = meter.Int64ObservableGauge(
		"runtime_go_gc_count_total",
		metric.WithDescription("Total number of completed GC cycles"),
	)
	if err != nil {
		return err
	}

	liveObjects, err = meter.Int64ObservableGauge(
		"runtime_go_mem_live_objects",
		metric.WithDescription("Number of live objects (Mallocs - Frees)"),
		metric.WithUnit("{object}"),
	)
	if err != nil {
		return err
	}

	numCPU, err = meter.Int64ObservableGauge(
		"runtime_go_num_cpu",
		metric.WithDescription("Number of logical CPUs available"),
		metric.WithUnit("{cpu}"),
	)
	if err != nil {
		return err
	}

	cgoCalls, err = meter.Int64ObservableGauge(
		"runtime_go_cgo_calls_total",
		metric.WithDescription("Total number of CGO calls made"),
	)
	if err != nil {
		return err
	}

	// Регистрируем один callback для всех runtime-gauge'ов сразу
	_, err = meter.RegisterCallback(
		runtimeCallback,
		goroutinesActive,
		heapAllocBytes,
		heapInuseBytes,
		gcCount,
		liveObjects,
		numCPU,
		cgoCalls,
	)
	if err != nil {
		return err
	}

	return nil
}

func runtimeCallback(_ context.Context, o metric.Observer) error {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	o.ObserveInt64(goroutinesActive, int64(runtime.NumGoroutine()))
	o.ObserveInt64(heapAllocBytes, int64(ms.HeapAlloc))
	o.ObserveInt64(heapInuseBytes, int64(ms.HeapInuse))
	o.ObserveInt64(gcCount, int64(ms.NumGC))
	o.ObserveInt64(liveObjects, int64(ms.Mallocs-ms.Frees))
	o.ObserveInt64(numCPU, int64(runtime.NumCPU()))
	o.ObserveInt64(cgoCalls, runtime.NumCgoCall())

	return nil
}
