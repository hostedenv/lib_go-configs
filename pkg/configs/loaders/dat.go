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
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Read the .dat file
	fileData, err := os.ReadFile(d.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", d.Path, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Decode the non-conventional format
	configMap, err := d.decodeConfigData(string(fileData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode config data: %w", err)
	}

	response := make(configs.LoadedConfigs)
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value, ok := configMap[key]
		if !ok {
			return nil, fmt.Errorf("config key %s not found", key)
		}
		response[key] = value
	}
	if err := ctx.Err(); err != nil {
		return nil, err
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
	if err = json.Unmarshal(jsonData, &configMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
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
