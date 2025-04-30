package loaders

import (
	"context"
	"fmt"
	"os"

	"github.com/hostedenv/hosted_go-config/pkg/configs"
)

type EnvVariablesConfigs struct {
}

func NewEnvVariablesConfigs() *EnvVariablesConfigs {
	return &EnvVariablesConfigs{}
}

func (e *EnvVariablesConfigs) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var loadedConfigs configs.LoadedConfigs
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		if !ok {
			return nil, fmt.Errorf("environment variable %s not found", key)
		}
		loadedConfigs[key] = value
	}
	return loadedConfigs, nil
}
