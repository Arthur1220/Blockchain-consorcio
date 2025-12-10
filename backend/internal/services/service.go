package services

import (
	"consorcio-api/internal/blockchain"
	"consorcio-api/internal/repository"
)

// ConsortiumService representa o serviço de consórcios.
type ConsortiumService struct {
	repo      *repository.ConsortiumRepository
	ethClient *blockchain.EthereumClient
}

// NewConsortiumService cria uma nova instância de ConsortiumService.
func NewConsortiumService(repo *repository.ConsortiumRepository, eth *blockchain.EthereumClient) *ConsortiumService {
	return &ConsortiumService{repo: repo, ethClient: eth}
}
