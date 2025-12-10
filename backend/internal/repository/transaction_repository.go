package repository

import (
	"consorcio-api/internal/models"
	"context"

	"github.com/google/uuid"
)

// LogTransaction salva o custo de gás.
func (r *ConsortiumRepository) LogTransaction(ctx context.Context, tx *models.TransactionHistory) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// GetUserTransactions agora traz o Consórcio associado para mostrarmos o título no extrato
func (r *ConsortiumRepository) GetUserTransactions(ctx context.Context, userID uuid.UUID) ([]models.TransactionHistory, error) {
	var list []models.TransactionHistory
	// Preload("Consortium") exige que exista a relação no model TransactionHistory (vamos ajustar o model abaixo)
	err := r.db.WithContext(ctx).Order("created_at desc").Where("user_id = ?", userID).Find(&list).Error
	return list, err
}
