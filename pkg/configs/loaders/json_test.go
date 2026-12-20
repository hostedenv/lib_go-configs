package loaders

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJsonFileConfigsLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	err := os.WriteFile(path, []byte(`{"APP_NAME":"demo","DEBUG":true,"RETRIES":3,"NESTED":{"a":1}}`), 0o600)
	require.NoError(t, err)

	loader := NewJsonFileConfigs(path)
	loaded, err := loader.Load(context.Background(), []string{"APP_NAME", "DEBUG", "RETRIES", "NESTED"})
	require.NoError(t, err)
	assert.Equal(t, "demo", loaded["APP_NAME"])
	assert.Equal(t, "true", loaded["DEBUG"])
	assert.Equal(t, "3", loaded["RETRIES"])
	assert.Equal(t, `{"a":1}`, loaded["NESTED"])
}

func TestJsonFileConfigsRejectsNullDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`null`), 0o600))

	_, err := NewJsonFileConfigs(path).Load(context.Background(), []string{"APP_NAME"})
	assert.Error(t, err)
}
