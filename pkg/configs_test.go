package configs

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfigs(t *testing.T) {
	err := os.Setenv("TEST_KEY", "test_value")
	defer func() {
		err = os.Unsetenv("TEST_KEY")
	}()

	configs := NewConfigs().WithConfig("TEST_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)
	assert.Equal(t, "test_value", loadedConfigs.GetConfig("TEST_KEY"))
}

func TestLoadConfigsMissingEnv(t *testing.T) {
	configs := NewConfigs().WithConfig("MISSING_KEY")
	_, err := configs.Load()
	assert.Error(t, err)
}

func TestGetIntConfig(t *testing.T) {
	err := os.Setenv("INT_KEY", "123")
	defer func() {
		err = os.Unsetenv("INT_KEY")
	}()

	configs := NewConfigs().WithConfig("INT_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	intValue, err := loadedConfigs.GetIntConfig("INT_KEY")
	assert.NoError(t, err)
	assert.Equal(t, 123, *intValue)
}

func TestGetIntConfigInvalidValue(t *testing.T) {
	err := os.Setenv("INVALID_INT_KEY", "abc")
	defer func() {
		err = os.Unsetenv("INVALID_INT_KEY")
	}()

	configs := NewConfigs().WithConfig("INVALID_INT_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	_, err = loadedConfigs.GetIntConfig("INVALID_INT_KEY")
	assert.Error(t, err)
}

func TestGetInt64Config(t *testing.T) {
	err := os.Setenv("INT64_KEY", "123456789012345")
	defer func() {
		err = os.Unsetenv("INT64_KEY")
	}()

	configs := NewConfigs().WithConfig("INT64_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	int64Value, err := loadedConfigs.GetInt64Config("INT64_KEY")
	assert.NoError(t, err)
	assert.Equal(t, int64(123456789012345), *int64Value)
}

func TestGetInt64ConfigInvalidValue(t *testing.T) {
	err := os.Setenv("INVALID_INT64_KEY", "abc")
	defer func() {
		err = os.Unsetenv("INVALID_INT64_KEY")
	}()

	configs := NewConfigs().WithConfig("INVALID_INT64_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	_, err = loadedConfigs.GetInt64Config("INVALID_INT64_KEY")
	assert.Error(t, err)
}

func TestGetBoolConfig(t *testing.T) {
	err := os.Setenv("BOOL_KEY", "true")
	defer func() {
		err = os.Unsetenv("BOOL_KEY")
	}()

	configs := NewConfigs().WithConfig("BOOL_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	boolValue, err := loadedConfigs.GetBollConfig("BOOL_KEY")
	assert.NoError(t, err)
	assert.Equal(t, true, *boolValue)
}

func TestGetBoolConfigInvalidValue(t *testing.T) {
	err := os.Setenv("INVALID_BOOL_KEY", "notabool")
	defer func() {
		err = os.Unsetenv("INVALID_BOOL_KEY")
	}()

	configs := NewConfigs().WithConfig("INVALID_BOOL_KEY")
	loadedConfigs, err := configs.Load()
	assert.NoError(t, err)

	_, err = loadedConfigs.GetBollConfig("INVALID_BOOL_KEY")
	assert.Error(t, err)
}
