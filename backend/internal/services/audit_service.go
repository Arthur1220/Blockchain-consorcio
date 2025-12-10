package services

import (
	"consorcio-api/internal/models"
	"context"
	"strings"

	"github.com/google/uuid"
)

// AuditConsortium é o "Juiz" do sistema.
// Ele compara a verdade do Banco de Dados (SQL) com a verdade da Blockchain.
// Retorna true se ambos concordarem sobre quem é o dono.
func (s *ConsortiumService) AuditConsortium(ctx context.Context, consortiumID uuid.UUID) (map[string]interface{}, error) {
	localData, err := s.repo.FindConsortiumByID(ctx, consortiumID)
	if err != nil {
		return nil, err
	}

	onChainHash, err := s.ethClient.GetConsortiumOwner(ctx, consortiumID)
	if err != nil {
		return nil, err
	}

	userOwner, _ := s.repo.FindUserByID(ctx, localData.UserID)

	localHashClean := strings.TrimPrefix(userOwner.WalletHash, "0x")
	chainHashClean := strings.TrimPrefix(onChainHash, "0x")
	isSync := strings.EqualFold(localHashClean, chainHashClean)

	return map[string]interface{}{
		"local_owner":           userOwner.Name,
		"is_integrity_valid":    isSync,
		"blockchain_owner_hash": chainHashClean,
	}, nil
}

// GetHistory busca a linha do tempo imutável direto da Blockchain.
func (s *ConsortiumService) GetHistory(ctx context.Context, consortiumID uuid.UUID) ([]models.HistoryRecord, error) {
	return s.ethClient.GetConsortiumHistory(ctx, consortiumID)
}

// GetFullAudit combina o estado atual + histórico completo.
func (s *ConsortiumService) GetFullAudit(ctx context.Context, id uuid.UUID) (*models.AuditResponse, error) {
	owner, err := s.ethClient.GetConsortiumOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	hist, err := s.ethClient.GetConsortiumHistory(ctx, id)
	if err != nil {
		return nil, err
	}
	return &models.AuditResponse{CurrentOwnerHash: owner, History: hist}, nil
}

// GetUserExtract retorna o extrato de transações de um usuário específico.
func (s *ConsortiumService) GetUserExtract(ctx context.Context, userID uuid.UUID) ([]models.TransactionHistory, error) {
	return s.repo.GetUserTransactions(ctx, userID)
}

// ListUserConsortiums lista todos os consórcios pertencentes a um usuário específico.
func (s *ConsortiumService) ListUserConsortiums(ctx context.Context, userID uuid.UUID) ([]models.Consortium, error) {
	return s.repo.FindConsortiumsByUserID(ctx, userID)
}
