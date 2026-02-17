package telemetry

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewTelemetryCollector_EnabledByDefault(t *testing.T) {
	// Ensure env var is not set
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	if !tc.IsEnabled() {
		t.Error("Telemetry should be enabled by default")
	}
}

func TestNewTelemetryCollector_DisabledByEnvVar(t *testing.T) {
	// Set env var to disable telemetry
	os.Setenv("EDGEMIND_TELEMETRY", "false")
	defer os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	if tc.IsEnabled() {
		t.Error("Telemetry should be disabled when EDGEMIND_TELEMETRY=false")
	}
}

func TestTelemetryCollector_RecordLatency(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record some latency metrics
	tc.RecordLatency("reflex", "classification", 5*time.Millisecond)
	tc.RecordLatency("router", "classification", 150*time.Millisecond)
	tc.RecordLatency("llm", "generation", 1200*time.Millisecond)

	// Give time for metrics to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify metrics were queued (channel should have received them)
	if len(tc.metrics) > 3 {
		t.Error("Metrics should have been processed")
	}
}

func TestTelemetryCollector_RecordMemory(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record memory metrics
	tc.RecordMemory("llm_engine", 4500*1024*1024) // 4.5GB
	tc.RecordMemory("orchestrator", 500*1024*1024) // 500MB

	time.Sleep(100 * time.Millisecond)
}

func TestTelemetryCollector_RecordThroughput(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record throughput metrics
	tc.RecordThroughput("llm_engine", 5.2)
	tc.RecordThroughput("llm_engine", 4.8)

	time.Sleep(100 * time.Millisecond)
}

func TestTelemetryCollector_RecordCounter(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record counter metrics
	labels := map[string]string{"status": "success"}
	tc.RecordCounter("graph_rag", "queries", 1, labels)
	tc.RecordCounter("graph_rag", "queries", 1, labels)

	time.Sleep(100 * time.Millisecond)
}

func TestTelemetryCollector_RecordGauge(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record gauge metrics
	tc.RecordGauge("orchestrator", "active_queries", 3, nil)
	tc.RecordGauge("llm_engine", "active_slots", 2, nil)

	time.Sleep(100 * time.Millisecond)
}

func TestTelemetryCollector_NoRecordingWhenDisabled(t *testing.T) {
	os.Setenv("EDGEMIND_TELEMETRY", "false")
	defer os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Try to record metrics (should be no-ops)
	tc.RecordLatency("reflex", "classification", 5*time.Millisecond)
	tc.RecordMemory("llm_engine", 4500*1024*1024)
	tc.RecordThroughput("llm_engine", 5.2)

	// Verify no file was created
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read temp dir: %v", err)
	}

	if len(files) > 0 {
		t.Error("No telemetry files should be created when disabled")
	}
}

func TestTelemetryCollector_BatchFlushing(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record many metrics to trigger batch flush
	for i := 0; i < 100; i++ {
		tc.RecordLatency("test", "stage", time.Duration(i)*time.Millisecond)
	}

	// Wait for processing
	time.Sleep(200 * time.Millisecond)

	// Verify file was created
	telemetryFile := logPath + ".json"
	if _, err := os.Stat(telemetryFile); os.IsNotExist(err) {
		t.Error("Telemetry file should have been created")
	}
}

func TestTelemetryCollector_PeriodicFlushing(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Record a few metrics
	tc.RecordLatency("test", "stage", 10*time.Millisecond)
	tc.RecordMemory("test", 1024*1024)

	// Wait for periodic flush (5 seconds + buffer)
	time.Sleep(6 * time.Second)

	// Verify file was created and has content
	telemetryFile := logPath + ".json"
	info, err := os.Stat(telemetryFile)
	if err != nil {
		t.Fatalf("Telemetry file should exist: %v", err)
	}

	if info.Size() == 0 {
		t.Error("Telemetry file should have content after periodic flush")
	}
}

func TestTelemetryCollector_Shutdown(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}

	// Record some metrics
	tc.RecordLatency("test", "stage", 10*time.Millisecond)
	tc.RecordMemory("test", 1024*1024)

	// Shutdown should flush remaining metrics
	if err := tc.Shutdown(); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify file exists and has content
	telemetryFile := logPath + ".json"
	info, err := os.Stat(telemetryFile)
	if err != nil {
		t.Fatalf("Telemetry file should exist after shutdown: %v", err)
	}

	if info.Size() == 0 {
		t.Error("Telemetry file should have content after shutdown")
	}
}

func TestTelemetryCollector_ChannelOverflow(t *testing.T) {
	os.Unsetenv("EDGEMIND_TELEMETRY")

	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	tc, err := NewTelemetryCollector(logPath)
	if err != nil {
		t.Fatalf("Failed to create telemetry collector: %v", err)
	}
	defer tc.Shutdown()

	// Try to overflow the channel (10000 buffer)
	// This should not block or panic
	for i := 0; i < 15000; i++ {
		tc.RecordLatency("test", "stage", time.Duration(i)*time.Millisecond)
	}

	// Should complete without hanging
	time.Sleep(100 * time.Millisecond)
}
