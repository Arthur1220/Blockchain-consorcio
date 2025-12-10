package repository

import (
	"consorcio-api/internal/models"
	"context"

	"github.com/google/uuid"
)

// CreateConsortium salva os metadados do consórcio.
func (r *ConsortiumRepository) CreateConsortium(ctx context.Context, c *models.Consortium) error {
	return r.db.WithContext(ctx).Create(c).Error
}

// ListConsortiums lista todos com pre-load do dono.
func (r *ConsortiumRepository) ListConsortiums(ctx context.Context) ([]models.Consortium, error) {
	var list []models.Consortium
	err := r.db.WithContext(ctx).Preload("User").Find(&list).Error
	return list, err
}

// FindConsortiumByID busca um específico com preload do dono.
func (r *ConsortiumRepository) FindConsortiumByID(ctx context.Context, id uuid.UUID) (*models.Consortium, error) {
	var c models.Consortium
	err := r.db.WithContext(ctx).Preload("User").First(&c, "id = ?", id).Error
	return &c, err
}

// UpdateConsortium atualiza todos os campos.
func (r *ConsortiumRepository) UpdateConsortium(ctx context.Context, c *models.Consortium) error {
	return r.db.WithContext(ctx).Save(c).Error
}

// FindConsortiumsByUserID filtra os consórcios de um dono.
func (r *ConsortiumRepository) FindConsortiumsByUserID(ctx context.Context, userID uuid.UUID) ([]models.Consortium, error) {
	var list []models.Consortium
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

// FindIncomingOffers busca consórcios onde o usuário foi marcado como comprador.
func (r *ConsortiumRepository) FindIncomingOffers(ctx context.Context, targetUserID uuid.UUID) ([]models.Consortium, error) {
	var list []models.Consortium
	// Trazemos também os dados do Vendedor (User) para mostrar na tela quem está vendendo
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("target_user_id = ?", targetUserID).
		Find(&list).Error
	return list, err
}

// --- MÁQUINA DE ESTADOS (FLUXO DE VENDA) ---

// StartTransfer define o comprador alvo e muda status para WAITING_PAYMENT.
func (r *ConsortiumRepository) StartTransfer(ctx context.Context, consortiumID uuid.UUID, targetUserID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Consortium{}).Where("id = ?", consortiumID).Updates(map[string]interface{}{
		"target_user_id": targetUserID,
		"status":         "WAITING_PAYMENT",
	}).Error
}

// UpdateStatus apenas muda o status (ex: WAITING_CONFIRMATION).
func (r *ConsortiumRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&models.Consortium{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateOwnerAndStatus finaliza a venda (troca o user_id e limpa target_user_id).
func (r *ConsortiumRepository) UpdateOwnerAndStatus(ctx context.Context, id uuid.UUID, newOwnerID uuid.UUID, status string, txHash string) error {
	return r.db.WithContext(ctx).Model(&models.Consortium{}).Where("id = ?", id).Updates(map[string]interface{}{
		"user_id":        newOwnerID,
		"target_user_id": nil, // Limpa o alvo, pois a venda acabou
		"status":         status,
		"tx_hash":        txHash,
	}).Error
}

// CancelTransfer reseta o consórcio para o estado inicial
func (r *ConsortiumRepository) CancelTransfer(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Consortium{}).Where("id = ?", id).Updates(map[string]interface{}{
		"target_user_id": nil,      // Remove o comprador
		"status":         "ACTIVE", // Volta a ficar disponível
	}).Error
}
