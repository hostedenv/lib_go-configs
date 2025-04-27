package configs

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Configs interface {
	Load() (Configs, error)
	WithConfig(key string) Configs
	GetConfig(key string) string
	GetIntConfig(key string) (*int, error)
	GetInt64Config(key string) (*int64, error)
	GetBollConfig(key string) (*bool, error)
}

type Config struct {
	key, value string
}

type configs struct {
	keys    []string
	configs []Config
}

func (a *configs) GetConfig(key string) string {
	for _, v := range a.configs {
		if v.key == key {
			return v.value
		}
	}
	return ""
}

func (a *configs) GetIntConfig(key string) (*int, error) {
	for _, v := range a.configs {
		if v.key == key {
			intValue, err := strconv.Atoi(v.value)
			if err != nil {
				return nil, fmt.Errorf("cannot return config as int: %s", key)
			}
			return &intValue, err
		}
	}
	return nil, fmt.Errorf("config not found: %s", key)
}

func (a *configs) GetInt64Config(key string) (*int64, error) {
	for _, v := range a.configs {
		if v.key == key {
			int64Value, err := strconv.ParseInt(v.value, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("cannot return config as int64: %s", key)
			}
			return &int64Value, err
		}
	}
	return nil, fmt.Errorf("config not found: %s", key)
}

func (a *configs) GetBollConfig(key string) (*bool, error) {
	for _, v := range a.configs {
		if v.key == key {
			boolValue, err := strconv.ParseBool(v.value)
			if err != nil {
				return nil, fmt.Errorf("cannot return config as bool: %s", key)
			}
			return &boolValue, err
		}
	}
	return nil, fmt.Errorf("config not found: %s", key)
}

func (a *configs) WithConfig(key string) Configs {
	a.keys = append(a.keys, key)
	return a
}

func (a *configs) Load() (Configs, error) {
	for _, v := range a.keys {
		env := os.Getenv(v)
		if env == "" {
			return nil, errors.New("cannot get env variable: " + v)
		}
		a.configs = append(a.configs, Config{
			key:   v,
			value: env,
		})
	}
	return a, nil
}

func NewConfigs() Configs {
	return &configs{}
}
