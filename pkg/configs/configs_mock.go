package configs

import (
	"context"

	"github.com/hostedenv/hosted_go-applications/pkg/domain/entities"
	"github.com/stretchr/testify/mock"
)

type MockConfigLoader struct {
	mock.Mock
}

func NewMockConfigLoader() *MockConfigLoader {
	return &MockConfigLoader{}
}

func (m *MockConfigLoader) Load(ctx context.Context, keys []string) (LoadedConfigs, error) {
	args := m.Called(ctx, keys)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(LoadedConfigs), nil
}

type MockConfigs struct {
	mock.Mock
}

func NewMockConfigs() *MockConfigs {
	return &MockConfigs{}
}

func (m *MockConfigs) AppName() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockConfigs) AppVersion() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockConfigs) Role() entities.EnvironmentRole {
	args := m.Called()
	return args.Get(0).(entities.EnvironmentRole)
}

func (m *MockConfigs) Environment() entities.EnvironmentScope {
	args := m.Called()
	return args.Get(0).(entities.EnvironmentScope)
}

func (m *MockConfigs) GetConfig(key string) (string, error) {
	args := m.Called(key)
	if args.Get(1) != nil {
		return "", args.Error(1)
	}
	return args.String(0), nil
}

func (m *MockConfigs) GetBoolConfig(key string) (*bool, error) {
	args := m.Called(key)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*bool), nil
}

func (m *MockConfigs) GetIntConfig(key string) (*int, error) {
	args := m.Called(key)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*int), nil
}

func (m *MockConfigs) GetInt64Config(key string) (*int64, error) {
	args := m.Called(key)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*int64), nil
}

func (m *MockConfigs) GetFloat64Config(key string) (*float64, error) {
	args := m.Called(key)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*float64), nil
}

func (m *MockConfigs) WithConfig(key string) Configs {
	args := m.Called(key)
	if args.Get(1) != nil {
		return args.Get(0).(Configs)
	}
	return nil
}

func (m *MockConfigs) WithLoader(loader ConfigLoader) Configs {
	args := m.Called(loader)
	if args.Get(1) != nil {
		return args.Get(0).(Configs)
	}
	return nil
}

func (m *MockConfigs) Load(ctx context.Context) (Configs, error) {
	args := m.Called(ctx)
	if args.Get(1) != nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(Configs), nil
}
