package configs

import "github.com/stretchr/testify/mock"

type Mock struct {
	mock.Mock
}

func (m *Mock) Load() (Configs, error) {
	args := m.Called()
	return args.Get(0).(Configs), args.Error(1)
}

func (m *Mock) WithConfig(key string) Configs {
	args := m.Called(key)
	return args.Get(0).(Configs)
}

func (m *Mock) GetConfig(key string) string {
	args := m.Called(key)
	return args.String(0)
}

func (m *Mock) GetIntConfig(key string) (*int, error) {
	args := m.Called(key)
	return args.Get(0).(*int), args.Error(1)
}

func (m *Mock) GetInt64Config(key string) (*int64, error) {
	args := m.Called(key)
	return args.Get(0).(*int64), args.Error(1)
}

func (m *Mock) GetBollConfig(key string) (*bool, error) {
	args := m.Called(key)
	return args.Get(0).(*bool), args.Error(1)
}
