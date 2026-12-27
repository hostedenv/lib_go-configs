package loaders

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/hostedenv/lib_go-configs/pkg/configs"
)

type EnvVariablesConfigs struct {
}

func NewEnvVariablesConfigs() *EnvVariablesConfigs {
	return &EnvVariablesConfigs{}
}

func (e *EnvVariablesConfigs) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	_ = godotenv.Load()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	loadedConfigs := configs.LoadedConfigs{}

	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Skip if already loaded as required key
		if _, exists := loadedConfigs[key]; exists {
			continue
		}
		value, ok := os.LookupEnv(key)
		if !ok {
			return nil, fmt.Errorf("environment variable %s not found", key)
		}
		loadedConfigs[key] = value
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return loadedConfigs, nil
}
