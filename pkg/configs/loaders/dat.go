package loaders

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/hostedenv/lib_go-configs/pkg/configs"
)

type DatFileConfigs struct {
	Path string
}

func NewDatFileConfigs(path string) *DatFileConfigs {
	return &DatFileConfigs{
		Path: path,
	}
}

func (d *DatFileConfigs) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Read the .dat file
	fileData, err := os.ReadFile(d.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", d.Path, err)
	}

	// Decode the non-conventional format
	configMap, err := d.decodeConfigData(string(fileData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode config data: %w", err)
	}

	// Extract only the requested keys
	response := make(configs.LoadedConfigs)
	for _, key := range keys {
		value, ok := configMap[key]
		if !ok {
			return nil, fmt.Errorf("config key %s not found", key)
		}
		if strings.Contains(value, "\n") {
			fmt.Printf("[DEBUG] DatFileConfigs.Load: Key '%s' has %d newlines (value length: %d)\n", key, strings.Count(value, "\n"), len(value))
		}
		response[key] = value
	}

	return response, nil
}

func (d *DatFileConfigs) decodeConfigData(encodedData string) (map[string]string, error) {
	// Remove custom prefix and suffix
	const prefix = "HEDCFG01"
	const suffix = "HEDCFG02"

	if !strings.HasPrefix(encodedData, prefix) {
		return nil, fmt.Errorf("invalid config format: missing prefix")
	}
	if !strings.HasSuffix(encodedData, suffix) {
		return nil, fmt.Errorf("invalid config format: missing suffix")
	}

	// Extract the encoded data (remove prefix and suffix)
	encoded := strings.TrimPrefix(encodedData, prefix)
	encoded = strings.TrimSuffix(encoded, suffix)

	// Reverse the string
	reversed := reverseString(encoded)

	// Decode base64
	jsonData, err := base64.StdEncoding.DecodeString(reversed)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	// Unmarshal JSON
	var configMap map[string]string
	if err := json.Unmarshal(jsonData, &configMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Debug: Check for newlines in decoded values
	for key, value := range configMap {
		if strings.Contains(value, "\n") {
			fmt.Printf("[DEBUG] DatFileConfigs.decodeConfigData: Key '%s' has %d newlines (value length: %d)\n", key, strings.Count(value, "\n"), len(value))
		}
	}

	return configMap, nil
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
