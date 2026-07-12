package model

import (
	"time"
)

type CommandEntry struct {
	Command 	string 		`yaml:"command"`
	Description string 		`yaml:"description,omitempty"`
	Tags 		[]string 	`yaml:"tags,omitempty"`
	CreatedAt 	time.Time 	`yaml:"created_at"`
	UpdatedAt 	time.Time 	`yaml:"updated_at"`
	UsageCount 	int 		`yaml:"usage_count"`
}

type Registry struct {
	Version		int 					`yaml:"version"`
	Commands	map[string]CommandEntry `yaml:"commands"`
}