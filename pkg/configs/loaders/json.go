package loaders

import (
	"context"
	"encoding/json"
	"fmt"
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
	var raw map[string]any
	if err = json.Unmarshal(file, &raw); err != nil {
		return nil, err
	}
	response := make(configs.LoadedConfigs, len(keys))
	for _, key := range keys {
		value, ok := raw[key]
		if !ok {
			return nil, fmt.Errorf("config key %s not found", key)
		}
		response[key] = stringifyConfigValue(value)
	}
	return response, nil
}

func stringifyConfigValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(encoded)
	}
}
