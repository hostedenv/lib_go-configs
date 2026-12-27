# Go Configs Library

[![Go Version](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org/)
[![Version](https://img.shields.io/badge/Version-v0.1.15-green.svg)](https://github.com/hostedenv/lib_go-configs)

A flexible and type-safe configuration management library for Go applications.

## Overview

The Go Configs library provides a simple and consistent way to manage application configurations from various sources. It supports loading configurations from environment variables, JSON files, and can be extended to support other sources.

## Features

- Load configurations from multiple sources (environment variables, JSON files, .dat files)
- Type-safe configuration retrieval (string, bool, int, int64, float64)
- Builder pattern for easy configuration
- Support for different application environments and roles
- Extensible loader interface for custom configuration sources
- Mock implementations for testing

## Installation

```bash
go get github.com/hostedenv/lib_go-configs
```

## Usage

Every call to `Load` also requires non-empty `APP_NAME`, `APP_VERSION`, `ROLE`, and `ENVIRONMENT` values from the configured loader, even if they are not added with `WithConfig`.

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hostedenv/lib_go-configs/pkg/configs"
    "github.com/hostedenv/lib_go-configs/pkg/configs/loaders"
)

func main() {
    // Create a new configs instance
    cfg := configs.NewConfigs()

    // Add configuration keys to load
    cfg = cfg.WithConfig("DATABASE_URL").
           WithConfig("API_KEY").
           WithConfig("DEBUG_MODE").
           WithConfig("MAX_CONNECTIONS")

    // Use environment variables loader
    envLoader := loaders.NewEnvVariablesConfigs()
    cfg = cfg.WithLoader(envLoader)

    // Load configurations
    loadedCfg, err := cfg.Load(context.Background())
    if err != nil {
        log.Fatalf("Failed to load configurations: %v", err)
    }

    // Get string configuration
    dbURL, err := loadedCfg.GetConfig("DATABASE_URL")
    if err != nil {
        log.Fatalf("Failed to get DATABASE_URL: %v", err)
    }
    fmt.Printf("Database URL loaded: %t\n", dbURL != "")

    // Get boolean configuration
    debugMode, err := loadedCfg.GetBoolConfig("DEBUG_MODE")
    if err != nil {
        log.Fatalf("Failed to get DEBUG_MODE: %v", err)
    }
    fmt.Printf("Debug mode: %v\n", *debugMode)

    // Get integer configuration
    maxConnections, err := loadedCfg.GetIntConfig("MAX_CONNECTIONS")
    if err != nil {
        log.Fatalf("Failed to get MAX_CONNECTIONS: %v", err)
    }
    fmt.Printf("Max connections: %d\n", *maxConnections)
}
```

### Using JSON File Loader

The JSON loader reads requested keys from the top level of the file. Dotted keys are treated literally; nested paths are not traversed. For example, this file can be used with the configuration below:

```json
{
  "APP_NAME": "my-app",
  "APP_VERSION": "1.0.0",
  "ROLE": "api",
  "ENVIRONMENT": "production",
  "DATABASE_URL": "postgres://localhost/my-app",
  "API_KEY": "replace-with-a-secret"
}
```

```go
// Create a JSON file loader
jsonLoader := loaders.NewJsonFileConfigs("config.json")

// Use the JSON loader
cfg := configs.NewConfigs().
        WithConfig("DATABASE_URL").
        WithConfig("API_KEY").
        WithLoader(jsonLoader)

// Load configurations
loadedCfg, err := cfg.Load(context.Background())
if err != nil {
    log.Fatalf("Failed to load configurations: %v", err)
}
```

### Using .dat File Loader (Non-conventional Format)

The `.dat` file loader reads configurations from a specially encoded file format used by some Hostedenv deployments. The encoding is reversible and is not encryption.

```go
// Create a .dat file loader
datLoader := loaders.NewDatFileConfigs("/etc/app/config.dat")

// Use the .dat loader
cfg := configs.NewConfigs().
        WithConfig("DATABASE_URL").
        WithConfig("API_KEY").
        WithConfig("DEBUG_MODE").
        WithLoader(datLoader)

// Load configurations
loadedCfg, err := cfg.Load(context.Background())
if err != nil {
    log.Fatalf("Failed to load configurations: %v", err)
}

// Get configurations
dbURL, _ := loadedCfg.GetConfig("DATABASE_URL")
apiKey, _ := loadedCfg.GetConfig("API_KEY")
```

**Note**: The `.dat` format is reversible encoding, not encryption. Treat `.dat` files as secrets and protect them with filesystem or secret-store permissions.

### Environment and Role Support

The library provides predefined environment and role constants:

```go
// Environments
configs.LocalEnvironment       // "local"
configs.RemoteEnvironment      // "remote"
configs.DevelopmentEnvironment // "development"
configs.TestEnvironment        // "test"
configs.StagingEnvironment     // "staging"
configs.SandboxEnvironment     // "sandbox"
configs.ProductionEnvironment  // "production"

// Roles
configs.ApiRole      // "api"
configs.ConsumerRole // "consumer"
configs.HandlerRole  // "handler"
configs.WorkerRole   // "worker"
```

### Creating Custom Loaders

You can create custom loaders by implementing the `ConfigLoader` interface:

```go
type CustomLoader struct {
    // Your loader fields
}

func (c *CustomLoader) Load(ctx context.Context, keys []string) (configs.LoadedConfigs, error) {
    // Your implementation to load configurations
    loadedConfigs := make(configs.LoadedConfigs)
    
    // Load configurations from your source
    for _, key := range keys {
        // Get value from your source
        value := getValueFromSource(key)
        loadedConfigs[key] = value
    }
    
    return loadedConfigs, nil
}
```

### Testing with Mocks

The library provides mock implementations for testing:

```go
import (
    "context"
    "testing"

    "github.com/hostedenv/lib_go-configs/pkg/configs"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestMyFunction(t *testing.T) {
    // Create a mock configs
    mockConfigs := configs.NewMockConfigs()
    
    // Set up expectations
    mockConfigs.On("GetConfig", "API_KEY").Return("test-api-key", nil)
    
    // Use the mock in your test
    result := myFunctionThatUsesConfigs(mockConfigs)
    
    // Assert results
    assert.Equal(t, expectedResult, result)
    
    // Verify expectations were met
    mockConfigs.AssertExpectations(t)
}
```

## License

This library is licensed under the [MIT License](LICENSE).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
