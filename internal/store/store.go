package store

import "github.com/Harshit-Kotecha/cmdx/internal/model"

type Store interface {
	Load() (*model.Registry, error)
	Save(*model.Registry) error
}