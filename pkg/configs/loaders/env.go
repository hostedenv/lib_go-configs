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
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = godotenv.Load()
	loadedConfigs := configs.LoadedConfigs{}

	for _, key := range keys {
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

	return loadedConfigs, nil
}
