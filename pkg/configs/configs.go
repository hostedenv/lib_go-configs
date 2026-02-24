package configs

import (
	"context"
	"fmt"
	"strconv"
)

// Tag is a key-value pair of string that can be used to identify a configuration or resource
type Tag string

// Role is the role of an application environment
type Role string

// Environment is the environment of an application
type Environment string

const (
	LocalEnvironment       Environment = "local"
	RemoteEnvironment      Environment = "remote"
	DevelopmentEnvironment Environment = "development"
	TestEnvironment        Environment = "test"
	StagingEnvironment     Environment = "staging"
	SandboxEnvironment     Environment = "sandbox"
	ProductionEnvironment  Environment = "production"
)

const (
	ApiRole      Role = "api"
	ConsumerRole Role = "consumer"
	HandlerRole  Role = "handler"
	WorkerRole   Role = "worker"
)

func NewTag(key, value string) Tag {
	return Tag(fmt.Sprintf("%s:%s", key, value))
}

type LoadedConfigs map[string]string

type ConfigLoader interface {
	Load(ctx context.Context, keys []string) (LoadedConfigs, error)
}

type Configs interface {
	AppName() string
	AppVersion() string
	Role() Role
	Environment() Environment
	GetConfig(key string) (string, error)
	GetBoolConfig(key string) (*bool, error)
	GetIntConfig(key string) (*int, error)
	GetInt64Config(key string) (*int64, error)
	GetFloat64Config(key string) (*float64, error)
	WithConfig(key string) Configs
	WithLoader(loader ConfigLoader) Configs
	Load(ctx context.Context) (Configs, error)
}

type configs struct {
	appName       string
	appVersion    string
	role          Role
	environment   Environment
	loader        ConfigLoader
	configKeys    []string
	loadedConfigs map[string]string
}

func NewConfigs() Configs {
	return &configs{
		loadedConfigs: make(map[string]string),
	}
}

func (c *configs) AppName() string {
	return c.appName
}

func (c *configs) AppVersion() string {
	return c.appVersion
}

func (c *configs) Role() Role {
	return c.role
}

func (c *configs) Environment() Environment {
	return c.environment
}

func (c *configs) GetConfig(key string) (string, error) {
	value, ok := c.getValue(key)
	if !ok {
		return "", configNotFoundError(key)
	}
	return value, nil
}

func (c *configs) GetBoolConfig(key string) (*bool, error) {
	value, ok := c.getValue(key)
	if !ok {
		return nil, configNotFoundError(key)
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, configCannotBeConverted(key, "bool")
	}
	return &parsed, nil
}

func (c *configs) GetIntConfig(key string) (*int, error) {
	value, ok := c.getValue(key)
	if !ok {
		return nil, configNotFoundError(key)
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, configCannotBeConverted(key, "int")
	}
	return &parsed, nil
}

func (c *configs) GetInt64Config(key string) (*int64, error) {
	value, ok := c.getValue(key)
	if !ok {
		return nil, configNotFoundError(key)
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, configCannotBeConverted(key, "int64")
	}
	return &parsed, nil
}

func (c *configs) GetFloat64Config(key string) (*float64, error) {
	value, ok := c.getValue(key)
	if !ok {
		return nil, configNotFoundError(key)
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, configCannotBeConverted(key, "float64")
	}
	return &parsed, nil
}

func (c *configs) WithConfig(key string) Configs {
	c.configKeys = append(c.configKeys, key)
	return c
}

func (c *configs) WithLoader(loader ConfigLoader) Configs {
	c.loader = loader
	return c
}

func (c *configs) Load(ctx context.Context) (Configs, error) {
	if c.loader == nil {
		return nil, fmt.Errorf("loader not defined")
	}

	// Add required keys to the list
	requiredKeys := []string{"APP_NAME", "APP_VERSION", "ROLE", "ENVIRONMENT"}
	allKeys := append(c.configKeys, requiredKeys...)

	loadedConfigs, err := c.loader.Load(ctx, allKeys)
	if err != nil {
		return nil, err
	}

	// Validate required keys are present and not empty
	appName, ok := loadedConfigs["APP_NAME"]
	if !ok || appName == "" {
		return nil, fmt.Errorf("required config APP_NAME not found or empty")
	}

	appVersion, ok := loadedConfigs["APP_VERSION"]
	if !ok || appVersion == "" {
		return nil, fmt.Errorf("required config APP_VERSION not found or empty")
	}

	roleStr, ok := loadedConfigs["ROLE"]
	if !ok || roleStr == "" {
		return nil, fmt.Errorf("required config ROLE not found or empty")
	}

	envStr, ok := loadedConfigs["ENVIRONMENT"]
	if !ok || envStr == "" {
		return nil, fmt.Errorf("required config ENVIRONMENT not found or empty")
	}

	c.appName = appName
	c.appVersion = appVersion
	c.role = Role(roleStr)
	c.environment = Environment(envStr)

	c.loadedConfigs = loadedConfigs
	for key, value := range loadedConfigs {
		c.loadedConfigs[key] = value
	}
	return c, nil
}

func (c *configs) getValue(key string) (string, bool) {
	value, ok := c.loadedConfigs[key]
	return value, ok
}

func configNotFoundError(key string) error {
	return fmt.Errorf("config key %s not found", key)
}

func configCannotBeConverted(key, parseType string) error {
	return fmt.Errorf("config key %s cannot be converted to %s", key, parseType)
}
