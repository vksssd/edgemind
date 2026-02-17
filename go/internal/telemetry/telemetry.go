// Package telemetry provides performance monitoring and metrics collection for EdgeMind.
package telemetry

import (
	"log"
	"os"
	"sync"
	"time"
)

// MetricType represents the type of metric being collected
type MetricType string

const (
	MetricTypeLatency    MetricType = "latency_ms"
	MetricTypeMemory     MetricType = "memory_bytes"
	MetricTypeThroughput MetricType = "throughput_tps"
	MetricTypeCounter    MetricType = "counter"
	MetricTypeGauge      MetricType = "gauge"
)

// Metric represents a single telemetry data point
type Metric struct {
	Timestamp  time.Time         `json:"timestamp"`
	Component  string            `json:"component"`
	MetricType MetricType        `json:"metric_type"`
	Value      float64           `json:"value"`
	Labels     map[string]string `json:"labels,omitempty"`
}

// TelemetryCollector collects and processes metrics from all system components
type TelemetryCollector struct {
	enabled bool
	metrics chan Metric
	writer  *MetricWriter
	wg      sync.WaitGroup
	done    chan struct{}
	mu      sync.RWMutex
}

// NewTelemetryCollector creates a new telemetry collector
// Telemetry is enabled by default unless EDGEMIND_TELEMETRY environment variable is set to "false"
func NewTelemetryCollector(logPath string) (*TelemetryCollector, error) {
	enabled := true
	if os.Getenv("EDGEMIND_TELEMETRY") == "false" {
		enabled = false
		log.Println("Telemetry disabled via EDGEMIND_TELEMETRY environment variable")
	}

	tc := &TelemetryCollector{
		enabled: enabled,
		metrics: make(chan Metric, 10000), // Buffered channel for high throughput
		done:    make(chan struct{}),
	}

	if enabled {
		writer, err := NewMetricWriter(logPath)
		if err != nil {
			return nil, err
		}
		tc.writer = writer

		// Start the processing loop
		tc.wg.Add(1)
		go tc.processingLoop()

		log.Printf("Telemetry enabled, writing to: %s", logPath)
	}

	return tc, nil
}

// IsEnabled returns whether telemetry collection is enabled
func (tc *TelemetryCollector) IsEnabled() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.enabled
}

// RecordLatency records a latency metric for a component and stage
func (tc *TelemetryCollector) RecordLatency(component, stage string, latency time.Duration) {
	if !tc.IsEnabled() {
		return
	}

	tc.recordMetric(Metric{
		Timestamp:  time.Now(),
		Component:  component,
		MetricType: MetricTypeLatency,
		Value:      float64(latency.Milliseconds()),
		Labels:     map[string]string{"stage": stage},
	})
}

// RecordMemory records a memory usage metric for a component
func (tc *TelemetryCollector) RecordMemory(component string, bytes int64) {
	if !tc.IsEnabled() {
		return
	}

	tc.recordMetric(Metric{
		Timestamp:  time.Now(),
		Component:  component,
		MetricType: MetricTypeMemory,
		Value:      float64(bytes),
		Labels:     map[string]string{},
	})
}

// RecordThroughput records a throughput metric (tokens per second)
func (tc *TelemetryCollector) RecordThroughput(component string, tokensPerSec float64) {
	if !tc.IsEnabled() {
		return
	}

	tc.recordMetric(Metric{
		Timestamp:  time.Now(),
		Component:  component,
		MetricType: MetricTypeThroughput,
		Value:      tokensPerSec,
		Labels:     map[string]string{},
	})
}

// RecordCounter records a counter metric with optional labels
func (tc *TelemetryCollector) RecordCounter(component, name string, value float64, labels map[string]string) {
	if !tc.IsEnabled() {
		return
	}

	if labels == nil {
		labels = make(map[string]string)
	}
	labels["name"] = name

	tc.recordMetric(Metric{
		Timestamp:  time.Now(),
		Component:  component,
		MetricType: MetricTypeCounter,
		Value:      value,
		Labels:     labels,
	})
}

// RecordGauge records a gauge metric with optional labels
func (tc *TelemetryCollector) RecordGauge(component, name string, value float64, labels map[string]string) {
	if !tc.IsEnabled() {
		return
	}

	if labels == nil {
		labels = make(map[string]string)
	}
	labels["name"] = name

	tc.recordMetric(Metric{
		Timestamp:  time.Now(),
		Component:  component,
		MetricType: MetricTypeGauge,
		Value:      value,
		Labels:     labels,
	})
}

// recordMetric sends a metric to the processing channel
func (tc *TelemetryCollector) recordMetric(metric Metric) {
	select {
	case tc.metrics <- metric:
		// Metric queued successfully
	default:
		// Channel full, drop metric to avoid blocking
		log.Println("Warning: Telemetry channel full, dropping metric")
	}
}

// processingLoop processes metrics in batches and writes them to storage
func (tc *TelemetryCollector) processingLoop() {
	defer tc.wg.Done()

	ticker := time.NewTicker(5 * time.Second) // Flush every 5 seconds per requirements
	defer ticker.Stop()

	batch := make([]Metric, 0, 1000)

	for {
		select {
		case metric := <-tc.metrics:
			batch = append(batch, metric)

			// Flush when batch reaches 1000 metrics
			if len(batch) >= 1000 {
				if err := tc.writer.WriteBatch(batch); err != nil {
					log.Printf("Error writing metrics batch: %v", err)
				}
				batch = batch[:0] // Reset batch
			}

		case <-ticker.C:
			// Periodic flush every 5 seconds
			if len(batch) > 0 {
				if err := tc.writer.WriteBatch(batch); err != nil {
					log.Printf("Error writing metrics batch: %v", err)
				}
				batch = batch[:0] // Reset batch
			}

			// Check file size and rotate if needed (100MB limit per requirements)
			if tc.writer != nil {
				if err := tc.writer.CheckAndRotate(); err != nil {
					log.Printf("Error rotating telemetry file: %v", err)
				}
			}

		case <-tc.done:
			// Flush remaining metrics before shutdown
			if len(batch) > 0 {
				if err := tc.writer.WriteBatch(batch); err != nil {
					log.Printf("Error writing final metrics batch: %v", err)
				}
			}
			return
		}
	}
}

// Shutdown gracefully shuts down the telemetry collector
func (tc *TelemetryCollector) Shutdown() error {
	if !tc.IsEnabled() {
		return nil
	}

	log.Println("Shutting down telemetry collector...")

	// Signal processing loop to stop
	close(tc.done)

	// Wait for processing loop to finish
	tc.wg.Wait()

	// Close the writer
	if tc.writer != nil {
		if err := tc.writer.Close(); err != nil {
			return err
		}
	}

	log.Println("Telemetry collector shut down successfully")
	return nil
}
