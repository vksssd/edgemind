package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewMetricWriter(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Verify file was created
	telemetryFile := logPath + ".json"
	if _, err := os.Stat(telemetryFile); os.IsNotExist(err) {
		t.Error("Telemetry file should have been created")
	}
}

func TestMetricWriter_WriteBatch(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Create test metrics
	metrics := []Metric{
		{
			Timestamp:  time.Now(),
			Component:  "test",
			MetricType: MetricTypeLatency,
			Value:      10.5,
			Labels:     map[string]string{"stage": "test"},
		},
		{
			Timestamp:  time.Now(),
			Component:  "test",
			MetricType: MetricTypeMemory,
			Value:      1024000,
			Labels:     map[string]string{},
		},
	}

	// Write batch
	if err := writer.WriteBatch(metrics); err != nil {
		t.Fatalf("Failed to write batch: %v", err)
	}

	// Close to flush
	writer.Close()

	// Read and verify file content
	telemetryFile := logPath + ".json"
	content, err := os.ReadFile(telemetryFile)
	if err != nil {
		t.Fatalf("Failed to read telemetry file: %v", err)
	}

	// Verify JSON format
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}

	// Verify each line is valid JSON
	for i, line := range lines {
		var metric Metric
		if err := json.Unmarshal([]byte(line), &metric); err != nil {
			t.Errorf("Line %d is not valid JSON: %v", i, err)
		}
	}
}

func TestMetricWriter_EmptyBatch(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Write empty batch (should be no-op)
	if err := writer.WriteBatch([]Metric{}); err != nil {
		t.Fatalf("Failed to write empty batch: %v", err)
	}
}

func TestMetricWriter_Size(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	initialSize := writer.Size()

	// Write some metrics
	metrics := []Metric{
		{
			Timestamp:  time.Now(),
			Component:  "test",
			MetricType: MetricTypeLatency,
			Value:      10.5,
			Labels:     map[string]string{"stage": "test"},
		},
	}

	if err := writer.WriteBatch(metrics); err != nil {
		t.Fatalf("Failed to write batch: %v", err)
	}

	newSize := writer.Size()
	if newSize <= initialSize {
		t.Error("Size should increase after writing metrics")
	}
}

func TestMetricWriter_Rotation(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Write initial metrics
	metrics := []Metric{
		{
			Timestamp:  time.Now(),
			Component:  "test",
			MetricType: MetricTypeLatency,
			Value:      10.5,
			Labels:     map[string]string{},
		},
	}

	if err := writer.WriteBatch(metrics); err != nil {
		t.Fatalf("Failed to write batch: %v", err)
	}

	// Force rotation
	if err := writer.Rotate(); err != nil {
		t.Fatalf("Failed to rotate: %v", err)
	}

	// Wait for compression to complete
	time.Sleep(500 * time.Millisecond)

	// Verify new file exists
	telemetryFile := logPath + ".json"
	if _, err := os.Stat(telemetryFile); os.IsNotExist(err) {
		t.Error("New telemetry file should exist after rotation")
	}

	// Verify rotated file was compressed (check for .gz file)
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read directory: %v", err)
	}

	foundGz := false
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".json.gz") {
			foundGz = true
			break
		}
	}

	if !foundGz {
		t.Error("Rotated file should be compressed to .gz")
	}
}

func TestMetricWriter_CheckAndRotate_NoRotationNeeded(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Write small amount of data
	metrics := []Metric{
		{
			Timestamp:  time.Now(),
			Component:  "test",
			MetricType: MetricTypeLatency,
			Value:      10.5,
			Labels:     map[string]string{},
		},
	}

	if err := writer.WriteBatch(metrics); err != nil {
		t.Fatalf("Failed to write batch: %v", err)
	}

	// Check and rotate (should not rotate)
	if err := writer.CheckAndRotate(); err != nil {
		t.Fatalf("CheckAndRotate failed: %v", err)
	}

	// Verify only one .json file exists (no rotation occurred)
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read directory: %v", err)
	}

	jsonCount := 0
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".json") && !strings.HasSuffix(file.Name(), ".json.gz") {
			jsonCount++
		}
	}

	if jsonCount != 1 {
		t.Errorf("Expected 1 .json file, got %d", jsonCount)
	}
}

func TestMetricWriter_CheckAndRotate_RotationNeeded(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Simulate large file by setting bytesWritten
	writer.mu.Lock()
	writer.bytesWritten = maxFileSizeBytes + 1
	writer.mu.Unlock()

	// Check and rotate (should rotate)
	if err := writer.CheckAndRotate(); err != nil {
		t.Fatalf("CheckAndRotate failed: %v", err)
	}

	// Verify size was reset
	if writer.Size() >= maxFileSizeBytes {
		t.Error("Size should be reset after rotation")
	}
}

func TestMetricWriter_JSONFormat(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "telemetry")

	writer, err := NewMetricWriter(logPath)
	if err != nil {
		t.Fatalf("Failed to create metric writer: %v", err)
	}
	defer writer.Close()

	// Create metrics with various types
	now := time.Now()
	metrics := []Metric{
		{
			Timestamp:  now,
			Component:  "reflex",
			MetricType: MetricTypeLatency,
			Value:      8.5,
			Labels:     map[string]string{"stage": "classification"},
		},
		{
			Timestamp:  now,
			Component:  "llm_engine",
			MetricType: MetricTypeMemory,
			Value:      4500000000,
			Labels:     map[string]string{},
		},
		{
			Timestamp:  now,
			Component:  "llm_engine",
			MetricType: MetricTypeThroughput,
			Value:      5.2,
			Labels:     map[string]string{},
		},
	}

	if err := writer.WriteBatch(metrics); err != nil {
		t.Fatalf("Failed to write batch: %v", err)
	}

	writer.Close()

	// Read and parse JSON
	telemetryFile := logPath + ".json"
	content, err := os.ReadFile(telemetryFile)
	if err != nil {
		t.Fatalf("Failed to read telemetry file: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) != 3 {
		t.Fatalf("Expected 3 lines, got %d", len(lines))
	}

	// Verify each metric
	for i, line := range lines {
		var metric Metric
		if err := json.Unmarshal([]byte(line), &metric); err != nil {
			t.Fatalf("Failed to parse metric %d: %v", i, err)
		}

		// Verify fields
		if metric.Component == "" {
			t.Errorf("Metric %d: component should not be empty", i)
		}
		if metric.MetricType == "" {
			t.Errorf("Metric %d: metric_type should not be empty", i)
		}
		if metric.Value == 0 {
			t.Errorf("Metric %d: value should not be zero", i)
		}
		if metric.Timestamp.IsZero() {
			t.Errorf("Metric %d: timestamp should not be zero", i)
		}
	}
}

func TestCompressFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")

	// Create test file
	content := []byte(`{"test": "data"}
{"test": "data2"}
{"test": "data3"}`)
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Compress file
	compressFile(testFile)

	// Wait for compression
	time.Sleep(200 * time.Millisecond)

	// Verify original file is gone
	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("Original file should be removed after compression")
	}

	// Verify compressed file exists
	gzFile := testFile + ".gz"
	if _, err := os.Stat(gzFile); os.IsNotExist(err) {
		t.Error("Compressed file should exist")
	}

	// Verify compressed file is smaller
	info, err := os.Stat(gzFile)
	if err != nil {
		t.Fatalf("Failed to stat compressed file: %v", err)
	}

	if info.Size() >= int64(len(content)) {
		t.Error("Compressed file should be smaller than original")
	}
}
