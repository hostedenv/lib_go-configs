package loaders

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/hostedenv/lib_go-configs/pkg/configs"
)

type JsonFileConfigs struct {
	path string
}

func NewJsonFileConfigs(path string) *JsonFileConfigs {
	return &JsonFileConfigs{path: path}
}

func (j *JsonFileConfigs) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := os.ReadFile(j.path)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(file))
	decoder.UseNumber()
	var raw map[string]any
	if err = decoder.Decode(&raw); err != nil {
		return nil, err
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("config file contains multiple JSON values")
		}
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("config file must contain a JSON object")
	}
	response := make(configs.LoadedConfigs, len(keys))
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value, ok := raw[key]
		if !ok {
			return nil, fmt.Errorf("config key %s not found", key)
		}
		response[key] = stringifyConfigValue(value)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return response, nil
}

func stringifyConfigValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(encoded)
	}
}
