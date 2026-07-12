package store_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Harshit-Kotecha/cmdx/internal/model"
	"github.com/Harshit-Kotecha/cmdx/internal/store"
	"github.com/stretchr/testify/require"
)

func TestYAMLStoreSaveAndLoad(t *testing.T) {
	dir := t.TempDir() // Create a temporary directory for testing
	fmt.Println("Temporary directory:", dir)
	path := filepath.Join(dir, "commands.yaml")

	s := store.NewYAMLStore(path)
	reg, err := s.Load()
	require.NoError(t, err)
	require.Empty(t, reg.Commands)

	reg.Commands["po"] = model.CommandEntry{Command: "kubectl get pods -n ccs"}
	require.NoError(t, s.Save(reg))

	loaded, err := s.Load()
	require.NoError(t, err)
	require.Equal(t, "kubectl get pods -n ccs", loaded.Commands["po"].Command)
}