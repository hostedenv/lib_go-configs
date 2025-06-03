package loaders

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/hostedenv/hosted_go-config/pkg/configs"
)

type JsonFileConfigs struct {
	path string
}

func (j *JsonFileConfigs) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var loadedConfigs configs.LoadedConfigs
	file, err := os.ReadFile(j.path)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(file, &loadedConfigs)
	if err != nil {
		return nil, err
	}
	var response configs.LoadedConfigs
	for _, key := range keys {
		if _, ok := loadedConfigs[key]; !ok {
			return nil, fmt.Errorf("config key %s not found", key)
		}
		response[key] = loadedConfigs[key]
	}
	return response, nil
}
