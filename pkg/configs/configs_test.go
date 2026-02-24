package configs

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewConfigs(t *testing.T) {
	t.Run("should create a new Configs object if called", func(t *testing.T) {
		c := NewConfigs()
		assert.NotNil(t, c)
	})

	t.Run("should initialize Configs with default values", func(t *testing.T) {
		c := NewConfigs().(*configs)
		assert.Empty(t, c.loadedConfigs)
		assert.Nil(t, c.loader)
		assert.Empty(t, c.configKeys)
		assert.Equal(t, "", c.appName)
		assert.Equal(t, "", c.appVersion)
	})
}

func TestConfigs_AppName(t *testing.T) {
	t.Run("should return the app name if appName is set", func(t *testing.T) {
		c := &configs{appName: "TestApp"}
		assert.Equal(t, "TestApp", c.AppName())
	})
}

func TestConfigs_AppVersion(t *testing.T) {
	t.Run("should return the app version if appVersion is set", func(t *testing.T) {
		c := &configs{appVersion: "v1.0.0"}
		assert.Equal(t, "v1.0.0", c.AppVersion())
	})
}

func TestConfigs_WithConfig(t *testing.T) {
	t.Run("should add a new config key", func(t *testing.T) {
		c := &configs{}
		c = c.WithConfig("new_key").(*configs)
		assert.Contains(t, c.configKeys, "new_key")
	})
}

func TestConfigs_WithLoader(t *testing.T) {
	t.Run("should set the loader", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		c := &configs{}
		c = c.WithLoader(mockLoader).(*configs)
		assert.Equal(t, mockLoader, c.loader)
	})
	t.Run("should overwrite existing loader", func(t *testing.T) {
		mockLoader1 := new(MockConfigLoader)
		mockLoader2 := new(MockConfigLoader)
		c := &configs{loader: mockLoader1}
		c = c.WithLoader(mockLoader2).(*configs)
		assert.Equal(t, mockLoader2, c.loader)
	})
	t.Run("should set loader to nil", func(t *testing.T) {
		c := &configs{}
		c = c.WithLoader(nil).(*configs)
		assert.Nil(t, c.loader)
	})
}

func TestConfigs_Load(t *testing.T) {
	t.Run("should return error if loader is not set", func(t *testing.T) {
		c := &configs{}
		_, err := c.Load(context.Background())
		assert.Error(t, err)
	})

	t.Run("should load configuration successfully", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_NAME":    "TestApp",
			"APP_VERSION": "v1.0.0",
			"ROLE":        "api",
			"ENVIRONMENT": "test",
			"key1":        "value1",
		}, nil)

		c := &configs{loader: mockLoader}
		loaded, err := c.Load(context.Background())
		assert.NoError(t, err)
		assert.Equal(t, "value1", loaded.(*configs).loadedConfigs["key1"])
		assert.Equal(t, "TestApp", loaded.(*configs).appName)
		assert.Equal(t, "v1.0.0", loaded.(*configs).appVersion)
		assert.Equal(t, Role("api"), loaded.(*configs).role)
		assert.Equal(t, Environment("test"), loaded.(*configs).environment)
	})
	t.Run("should return error if loader return error", func(t *testing.T) {
		mockLoader := NewMockConfigLoader()
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(nil, errors.New("error"))
		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.Error(t, err)
	})

	t.Run("should return error if APP_NAME is missing", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_VERSION": "v1.0.0",
			"ROLE":        "api",
			"ENVIRONMENT": "test",
		}, nil)

		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.EqualError(t, err, "required config APP_NAME not found or empty")
	})

	t.Run("should return error if APP_NAME is empty", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_NAME":    "",
			"APP_VERSION": "v1.0.0",
			"ROLE":        "api",
			"ENVIRONMENT": "test",
		}, nil)

		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.EqualError(t, err, "required config APP_NAME not found or empty")
	})

	t.Run("should return error if APP_VERSION is missing", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_NAME":    "TestApp",
			"ROLE":        "api",
			"ENVIRONMENT": "test",
		}, nil)

		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.EqualError(t, err, "required config APP_VERSION not found or empty")
	})

	t.Run("should return error if ROLE is missing", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_NAME":    "TestApp",
			"APP_VERSION": "v1.0.0",
			"ENVIRONMENT": "test",
		}, nil)

		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.EqualError(t, err, "required config ROLE not found or empty")
	})

	t.Run("should return error if ENVIRONMENT is missing", func(t *testing.T) {
		mockLoader := new(MockConfigLoader)
		mockLoader.On("Load", mock.Anything, mock.Anything).Return(LoadedConfigs{
			"APP_NAME":    "TestApp",
			"APP_VERSION": "v1.0.0",
			"ROLE":        "api",
		}, nil)

		c := &configs{loader: mockLoader}
		_, err := c.Load(context.Background())
		assert.EqualError(t, err, "required config ENVIRONMENT not found or empty")
	})
}

func TestConfigs_Role(t *testing.T) {
	t.Run("should return the role if role is set", func(t *testing.T) {
		role := Role("admin")
		c := &configs{role: role}
		assert.Equal(t, role, c.Role())
	})
}

func TestConfigs_Environment(t *testing.T) {
	t.Run("should return the environment scope if environment is set", func(t *testing.T) {
		env := Environment("production")
		c := &configs{environment: env}
		assert.Equal(t, env, c.Environment())
	})
}

func TestConfigs_GetConfig(t *testing.T) {
	t.Run("should return the config value if key exists", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "value1"}}
		got, err := c.GetConfig("key1")
		assert.NoError(t, err)
		assert.Equal(t, "value1", got)
	})
	t.Run("should handle keys with different casing", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"KEY1": "value1"}}
		_, err := c.GetConfig("key1")
		assert.EqualError(t, err, "config key key1 not found")
	})
	t.Run("should trim whitespace from key and still return error", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "value1"}}
		_, err := c.GetConfig(" key1 ")
		assert.EqualError(t, err, "config key  key1  not found")
	})
	t.Run("should return error if config key does not exist", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{}}
		_, err := c.GetConfig("key1")
		assert.EqualError(t, err, "config key key1 not found")
	})
}

func TestConfigs_GetBoolConfig(t *testing.T) {
	t.Run("should return bool value if config value is a valid boolean string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "true"}}
		got, err := c.GetBoolConfig("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.True(t, *got)
	})
	t.Run("should return false for 'false' string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "false"}}
		got, err := c.GetBoolConfig("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.False(t, *got)
	})
	t.Run("should return error if config value cannot be converted to bool", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "not_a_bool"}}
		_, err := c.GetBoolConfig("key1")
		assert.EqualError(t, err, "config key key1 cannot be converted to bool")
	})
	t.Run("should return error on empty string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": ""}}
		_, err := c.GetBoolConfig("key1")
		assert.EqualError(t, err, "config key key1 cannot be converted to bool")
	})
	t.Run("should return error if the key does not exist", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{}}
		_, err := c.GetBoolConfig("key_missing")
		assert.EqualError(t, err, "config key key_missing not found")
	})
}

func TestConfigs_GetIntConfig(t *testing.T) {
	t.Run("should return int value if config value is a valid integer string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "123"}}
		got, err := c.GetIntConfig("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, 123, *got)
	})
	t.Run("should return error if config value cannot be converted to int", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "not_an_int"}}
		_, err := c.GetIntConfig("key1")
		assert.EqualError(t, err, "config key key1 cannot be converted to int")
	})
	t.Run("should return error if key does not exist", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{}}
		_, err := c.GetIntConfig("key1")
		assert.EqualError(t, err, "config key key1 not found")
	})
	t.Run("should handle negative integers", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "-123"}}
		got, err := c.GetIntConfig("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, -123, *got)
	})
	t.Run("should handle zero value", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "0"}}
		got, err := c.GetIntConfig("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, 0, *got)
	})
}

func TestConfigs_GetInt64Config(t *testing.T) {
	t.Run("should return int64 value if config value is a valid int64 string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "123456789"}}
		got, err := c.GetInt64Config("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, int64(123456789), *got)
	})
	t.Run("should return error if config value cannot be converted to int64", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "not_an_int64"}}
		_, err := c.GetInt64Config("key1")
		assert.EqualError(t, err, "config key key1 cannot be converted to int64")
	})
	t.Run("should return error if key does not exist", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{}}
		_, err := c.GetInt64Config("key_missing")
		assert.EqualError(t, err, "config key key_missing not found")
	})
}

func TestConfigs_GetFloat64Config(t *testing.T) {
	t.Run("should return float64 value if config value is a valid float64 string", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "123.45"}}
		got, err := c.GetFloat64Config("key1")
		assert.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, 123.45, *got)
	})
	t.Run("should return error if config value cannot be converted to float64", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{"key1": "not_a_float"}}
		_, err := c.GetFloat64Config("key1")
		assert.EqualError(t, err, "config key key1 cannot be converted to float64")
	})
	t.Run("should return error if key does not exist", func(t *testing.T) {
		c := &configs{loadedConfigs: map[string]string{}}
		_, err := c.GetFloat64Config("key_missing")
		assert.EqualError(t, err, "config key key_missing not found")
	})
}

func TestNewMockConfigLoader(t *testing.T) {
	t.Run("should create a mock config loader", func(t *testing.T) {
		mockConfigLoader := NewMockConfigLoader()
		assert.NotNil(t, mockConfigLoader)
		assert.IsType(t, &MockConfigLoader{}, mockConfigLoader)
		assert.Implements(t, (*ConfigLoader)(nil), mockConfigLoader)
	})
}

func TestMockConfigLoader_Load(t *testing.T) {
	t.Run("should return error", func(t *testing.T) {
		mockConfigLoader := NewMockConfigLoader()
		mockConfigLoader.On("Load", mock.Anything, mock.Anything).Return(nil, errors.New("error"))
		_, _ = mockConfigLoader.Load(context.Background(), []string{"key1", "key2"})
		mockConfigLoader.AssertExpectations(t)
	})
	t.Run("should return loaded configs", func(t *testing.T) {
		mockConfigLoader := NewMockConfigLoader()
		loadedConfigs := LoadedConfigs{"key1": "123", "key2": "456"}
		mockConfigLoader.On("Load", mock.Anything, mock.Anything).Return(loadedConfigs, nil)
		loaded, err := mockConfigLoader.Load(context.Background(), []string{"key1", "key2"})
		assert.Equal(t, loaded, loadedConfigs)
		assert.NoError(t, err)
		mockConfigLoader.AssertExpectations(t)
	})
}

func TestNewMockConfig(t *testing.T) {
	t.Run("should create a mock config", func(t *testing.T) {
		mockConfigs := NewMockConfigs()
		assert.NotNil(t, mockConfigs)
		assert.IsType(t, &MockConfigs{}, mockConfigs)
		assert.Implements(t, (*Configs)(nil), mockConfigs)
	})
}
