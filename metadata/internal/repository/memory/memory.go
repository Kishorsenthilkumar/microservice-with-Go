package memory

import (
	"context"
	"movieexample.com/metadata/internal/repository"
	"movieexample.com/metadata/pkg/model"
	"sync"
)

type Repository struct {
	sync.RWMutex
	data map[string]*model.Metadata
}

func New() *Repository {
	return &Repository{data: map[string]*model.Metadata{}}
}
