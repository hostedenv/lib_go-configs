package loaders

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestDatFileConfigs_Load(t *testing.T) {
	// Create a temporary .dat file with encoded config
	testConfig := map[string]string{
		"DATABASE_URL": "postgres://localhost:5432/testdb",
		"API_KEY":      "test-api-key",
		"DEBUG_MODE":   "true",
	}

	// Encode the config using the same format as the playground service
	encodedData := encodeTestConfig(testConfig)

	// Create temporary file
	tmpFile, err := os.CreateTemp("", "test-config-*.dat")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write encoded data to file
	if _, err := tmpFile.WriteString(encodedData); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Create loader
	loader := NewDatFileConfigs(tmpFile.Name())

	// Test loading all keys
	ctx := context.Background()
	loadedConfigs, err := loader.Load(ctx, []string{"DATABASE_URL", "API_KEY", "DEBUG_MODE"})
	if err != nil {
		t.Fatalf("Failed to load configs: %v", err)
	}

	// Verify loaded configs
	if loadedConfigs["DATABASE_URL"] != testConfig["DATABASE_URL"] {
		t.Errorf("Expected DATABASE_URL=%s, got %s", testConfig["DATABASE_URL"], loadedConfigs["DATABASE_URL"])
	}
	if loadedConfigs["API_KEY"] != testConfig["API_KEY"] {
		t.Errorf("Expected API_KEY=%s, got %s", testConfig["API_KEY"], loadedConfigs["API_KEY"])
	}
	if loadedConfigs["DEBUG_MODE"] != testConfig["DEBUG_MODE"] {
		t.Errorf("Expected DEBUG_MODE=%s, got %s", testConfig["DEBUG_MODE"], loadedConfigs["DEBUG_MODE"])
	}
}

func TestDatFileConfigs_Load_MissingKey(t *testing.T) {
	// Create a temporary .dat file with encoded config
	testConfig := map[string]string{
		"DATABASE_URL": "postgres://localhost:5432/testdb",
	}

	encodedData := encodeTestConfig(testConfig)

	tmpFile, err := os.CreateTemp("", "test-config-*.dat")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(encodedData); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	loader := NewDatFileConfigs(tmpFile.Name())

	ctx := context.Background()
	_, err = loader.Load(ctx, []string{"MISSING_KEY"})
	if err == nil {
		t.Error("Expected error for missing key, got nil")
	}
}

func TestDatFileConfigs_Load_InvalidFile(t *testing.T) {
	loader := NewDatFileConfigs("/nonexistent/file.dat")

	ctx := context.Background()
	_, err := loader.Load(ctx, []string{"KEY"})
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestDatFileConfigs_Load_InvalidFormat(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test-config-*.dat")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write invalid data
	if _, err := tmpFile.WriteString("invalid-format"); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	loader := NewDatFileConfigs(tmpFile.Name())

	ctx := context.Background()
	_, err = loader.Load(ctx, []string{"KEY"})
	if err == nil {
		t.Error("Expected error for invalid format, got nil")
	}
}

// Helper function to encode config in the same format as playground service
func encodeTestConfig(config map[string]string) string {
	jsonData, _ := json.Marshal(config)
	encoded := base64.StdEncoding.EncodeToString(jsonData)
	reversed := reverseString(encoded)
	return fmt.Sprintf("HEDCFG01%sHEDCFG02", reversed)
}
