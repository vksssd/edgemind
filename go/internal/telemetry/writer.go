package telemetry

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	maxFileSizeBytes = 100 * 1024 * 1024 // 100MB per requirements
)

// MetricWriter handles writing metrics to JSON files with rotation and compression
type MetricWriter struct {
	basePath    string
	currentFile *os.File
	encoder     *json.Encoder
	mu          sync.Mutex
	bytesWritten int64
}

// NewMetricWriter creates a new metric writer
func NewMetricWriter(basePath string) (*MetricWriter, error) {
	// Ensure directory exists
	dir := filepath.Dir(basePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create telemetry directory: %w", err)
	}

	mw := &MetricWriter{
		basePath: basePath,
	}

	// Open initial file
	if err := mw.openFile(); err != nil {
		return nil, err
	}

	return mw, nil
}

// openFile opens a new telemetry file for writing
func (mw *MetricWriter) openFile() error {
	filename := mw.basePath + ".json"
	
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open telemetry file: %w", err)
	}

	// Get current file size
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return fmt.Errorf("failed to stat telemetry file: %w", err)
	}

	mw.currentFile = file
	mw.encoder = json.NewEncoder(file)
	mw.bytesWritten = info.Size()

	return nil
}

// WriteBatch writes a batch of metrics to the file
func (mw *MetricWriter) WriteBatch(metrics []Metric) error {
	if len(metrics) == 0 {
		return nil
	}

	mw.mu.Lock()
	defer mw.mu.Unlock()

	for _, metric := range metrics {
		if err := mw.encoder.Encode(metric); err != nil {
			return fmt.Errorf("failed to encode metric: %w", err)
		}
		
		// Estimate bytes written (approximate)
		// Each JSON line is roughly 150-200 bytes
		mw.bytesWritten += 180
	}

	return nil
}

// Size returns the current file size in bytes
func (mw *MetricWriter) Size() int64 {
	mw.mu.Lock()
	defer mw.mu.Unlock()
	return mw.bytesWritten
}

// CheckAndRotate checks if the file needs rotation and performs it if necessary
func (mw *MetricWriter) CheckAndRotate() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	if mw.bytesWritten < maxFileSizeBytes {
		return nil
	}

	return mw.rotateUnlocked()
}

// Rotate forces a file rotation
func (mw *MetricWriter) Rotate() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()
	return mw.rotateUnlocked()
}

// rotateUnlocked performs the actual rotation (caller must hold lock)
func (mw *MetricWriter) rotateUnlocked() error {
	// Close current file
	if mw.currentFile != nil {
		if err := mw.currentFile.Close(); err != nil {
			return fmt.Errorf("failed to close current file: %w", err)
		}
	}

	// Rename current file with timestamp
	oldPath := mw.basePath + ".json"
	timestamp := time.Now().Format("20060102-150405")
	newPath := fmt.Sprintf("%s.%s.json", mw.basePath, timestamp)

	if err := os.Rename(oldPath, newPath); err != nil {
		// If file doesn't exist, that's okay (might be first rotation)
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to rename telemetry file: %w", err)
		}
	}

	// Compress the rotated file in background
	if _, err := os.Stat(newPath); err == nil {
		go compressFile(newPath)
	}

	// Open new file
	mw.bytesWritten = 0
	return mw.openFile()
}

// Close closes the metric writer
func (mw *MetricWriter) Close() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	if mw.currentFile != nil {
		return mw.currentFile.Close()
	}
	return nil
}

// compressFile compresses a telemetry file with gzip and removes the original
func compressFile(path string) {
	gzPath := path + ".gz"

	// Open source file
	src, err := os.Open(path)
	if err != nil {
		fmt.Printf("Error opening file for compression: %v\n", err)
		return
	}
	defer src.Close()

	// Create gzip file
	dst, err := os.Create(gzPath)
	if err != nil {
		fmt.Printf("Error creating gzip file: %v\n", err)
		return
	}
	defer dst.Close()

	// Create gzip writer
	gzWriter := gzip.NewWriter(dst)
	defer gzWriter.Close()

	// Copy and compress
	if _, err := io.Copy(gzWriter, src); err != nil {
		fmt.Printf("Error compressing file: %v\n", err)
		return
	}

	// Close gzip writer to flush
	if err := gzWriter.Close(); err != nil {
		fmt.Printf("Error closing gzip writer: %v\n", err)
		return
	}

	// Close destination file
	if err := dst.Close(); err != nil {
		fmt.Printf("Error closing gzip file: %v\n", err)
		return
	}

	// Remove original file
	if err := os.Remove(path); err != nil {
		fmt.Printf("Error removing original file: %v\n", err)
		return
	}

	fmt.Printf("Compressed telemetry file: %s -> %s\n", path, gzPath)
}
