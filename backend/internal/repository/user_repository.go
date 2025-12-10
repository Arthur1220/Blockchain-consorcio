package repository

import (
	"consorcio-api/internal/models"
	"context"

	"github.com/google/uuid"
)

// CreateUser insere novo usuário.
func (r *ConsortiumRepository) CreateUser(ctx context.Context, user *models.User) error {
	// WithContext(ctx): Se a req HTTP for cancelada, o Postgres cancela o INSERT.
	return r.db.WithContext(ctx).Create(user).Error
}

// FindUserByID busca por UUID.
func (r *ConsortiumRepository) FindUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error
	return &user, err
}

// FindUserByEmail busca por Email (Usado no Login).
func (r *ConsortiumRepository) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	return &user, err
}
