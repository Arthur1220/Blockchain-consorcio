package services

import (
	"consorcio-api/internal/models"
	"context"
	"errors"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
)

// CreateConsortium implementa o padrão "Dual Write" (Escrita Dupla).
func (s *ConsortiumService) CreateConsortium(ctx context.Context, userID uuid.UUID, req *models.Consortium) (*models.Consortium, error) {
	log.Printf("🆕 [Service] Iniciando registro de consórcio: %s", req.Title)

	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, errors.New("usuário não encontrado")
	}

	req.UserID = userID
	req.TargetUserID = nil
	req.Status = "PROCESSING"

	if err := s.repo.CreateConsortium(ctx, req); err != nil {
		return nil, err
	}

	// Blockchain Call
	txHash, err := s.ethClient.RegisterConsortium(ctx, req.ID, user.WalletHash)
	if err != nil {
		log.Printf("❌ Falha na Blockchain: %v", err)
		req.Status = "ERROR_BLOCKCHAIN"
		s.repo.UpdateConsortium(ctx, req)
		return nil, err
	}

	// Logar Custos
	gas, price, cost, err := s.ethClient.GetTransactionCost(ctx, txHash)
	if err == nil {
		s.repo.LogTransaction(ctx, &models.TransactionHistory{
			UserID:        userID,
			ConsortiumID:  req.ID,
			OperationType: "REGISTRO",
			TxHash:        txHash,
			GasUsed:       gas,
			GasPrice:      price.Uint64(),
			CostInEth:     cost,
		})
	}

	req.TxHash = txHash
	req.Status = "ACTIVE"
	s.repo.UpdateConsortium(ctx, req)

	log.Printf("✅ (3/3) Sucesso! Consórcio registrado e minerado. TX: %s", txHash)
	return req, nil
}

// ListAll busca todos os consórcios.
func (s *ConsortiumService) ListAll(ctx context.Context) ([]models.Consortium, error) {
	return s.repo.ListConsortiums(ctx)
}

// ListIncomingOffers lista ofertas recebidas pelo usuário.
func (s *ConsortiumService) ListIncomingOffers(ctx context.Context, targetUserID uuid.UUID) ([]models.Consortium, error) {
	return s.repo.FindIncomingOffers(ctx, targetUserID)
}

// ==========================================
// 🔄 MÁQUINA DE ESTADOS DE TRANSFERÊNCIA
// ==========================================

// Etapa 1: Vendedor Inicia
func (s *ConsortiumService) InitiateTransfer(ctx context.Context, consortiumID, ownerID, buyerID uuid.UUID) error {
	c, err := s.repo.FindConsortiumByID(ctx, consortiumID)
	if err != nil {
		return err
	}

	if c.UserID != ownerID {
		return errors.New("apenas o dono pode iniciar a venda")
	}

	if c.Status != "ACTIVE" {
		return errors.New("consórcio não está ativo para venda")
	}

	return s.repo.StartTransfer(ctx, consortiumID, buyerID)
}

// Etapa 2: Comprador Confirma
func (s *ConsortiumService) ConfirmPayment(ctx context.Context, consortiumID, buyerID uuid.UUID) error {
	c, err := s.repo.FindConsortiumByID(ctx, consortiumID)
	if err != nil {
		return err
	}

	if c.TargetUserID == nil || *c.TargetUserID != buyerID {
		return errors.New("você não é o comprador designado para este item")
	}

	return s.repo.UpdateStatus(ctx, consortiumID, "WAITING_CONFIRMATION")
}

// Etapa 3: Vendedor Finaliza (Blockchain)
func (s *ConsortiumService) FinalizeTransfer(ctx context.Context, consortiumID, ownerID uuid.UUID) (string, error) {
	c, err := s.repo.FindConsortiumByID(ctx, consortiumID)
	if err != nil {
		return "", err
	}

	if c.UserID != ownerID {
		return "", errors.New("apenas o dono pode finalizar")
	}

	if c.Status != "WAITING_CONFIRMATION" {
		return "", errors.New("o comprador ainda não confirmou o pagamento")
	}

	log.Println("💰 Pagamento confirmado! Iniciando Blockchain...")

	buyer, err := s.repo.FindUserByID(ctx, *c.TargetUserID)
	if err != nil {
		return "", err
	}

	metaData := "Transferencia de " + c.Title
	metaHash := crypto.Keccak256Hash([]byte(metaData)).Hex()

	// Envia para Blockchain
	txHash, err := s.ethClient.TransferConsortium(ctx, c.ID, buyer.WalletHash, metaHash)
	if err != nil {
		return "", err
	}

	// Logar Custos (Vendedor paga o gás)
	gas, price, cost, err := s.ethClient.GetTransactionCost(ctx, txHash)
	if err == nil {
		s.repo.LogTransaction(ctx, &models.TransactionHistory{
			UserID:        ownerID,
			ConsortiumID:  c.ID,
			OperationType: "TRANSFERENCIA",
			TxHash:        txHash,
			GasUsed:       gas,
			GasPrice:      price.Uint64(),
			CostInEth:     cost,
		})
	}

	err = s.repo.UpdateOwnerAndStatus(ctx, c.ID, buyer.ID, "TRANSFERRED", txHash)
	return txHash, err
}

// CancelTransfer permite ao vendedor abortar a venda.
func (s *ConsortiumService) CancelTransfer(ctx context.Context, consortiumID, ownerID uuid.UUID) error {
	c, err := s.repo.FindConsortiumByID(ctx, consortiumID)
	if err != nil {
		return err
	}

	if c.UserID != ownerID {
		return errors.New("apenas o dono pode cancelar")
	}

	if c.Status == "TRANSFERRED" {
		return errors.New("transação já finalizada, impossível cancelar")
	}

	return s.repo.CancelTransfer(ctx, consortiumID)
}
