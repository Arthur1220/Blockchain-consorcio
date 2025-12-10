package repository

import "gorm.io/gorm"

// ConsortiumRepository é a struct base.
type ConsortiumRepository struct {
	db *gorm.DB
}

// NewConsortiumRepository cria uma nova instância de ConsortiumRepository.
func NewConsortiumRepository(db *gorm.DB) *ConsortiumRepository {
	return &ConsortiumRepository{db: db}
}
