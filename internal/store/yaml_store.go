package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Harshit-Kotecha/cmdx/internal/model"
	"go.yaml.in/yaml/v3"
)

type YAMLStore struct {
	path string
}

func NewYAMLStore(path string) *YAMLStore {
	return &YAMLStore{path: path}
}

func (s *YAMLStore) Load() (*model.Registry, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return &model.Registry{Version: 1, Commands: map[string]model.CommandEntry{}}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to read YAML file: %w", err)
	}

	var reg model.Registry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML data: %w", err)
	}
	if reg.Commands == nil {
		reg.Commands = make(map[string]model.CommandEntry)
	}
	// Parse YAML data into model.Registry
	return &reg, nil
}

func (s *YAMLStore) Save(reg *model.Registry) error {
	data, err := yaml.Marshal(reg)
	if err != nil {
		return fmt.Errorf("failed to marshal YAML data: %w", err)
	}
	dir := filepath.Dir(s.path)
	// 0o755 -> 7 means user have read, write and execute permission,
	// 5 means group have read and execute permission,
	// 5 means others have read and execute permission
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".commands-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("failed to write to temp file %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("failed to rename/replace temp file: %w", err)
	}
	return nil
}
