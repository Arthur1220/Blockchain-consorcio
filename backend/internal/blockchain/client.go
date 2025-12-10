package blockchain

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"sync"
	"time"

	"consorcio-api/contract"
	"consorcio-api/internal/config"
	"consorcio-api/internal/models"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/google/uuid"
)

// EthereumClient representa o cliente Ethereum.
type EthereumClient struct {
	client   *ethclient.Client
	contract *contract.Contract
	auth     *bind.TransactOpts
	mu       sync.Mutex
}

// InitClient recebe a Config injetada.
func InitClient(cfg *config.Config) (*EthereumClient, error) {
	log.Printf("🔌 [Blockchain] Conectando em %s...", cfg.BlockchainNodeURL)

	client, err := ethclient.Dial(cfg.BlockchainNodeURL)
	if err != nil {
		return nil, fmt.Errorf("falha connection: %v", err)
	}

	pk, err := crypto.HexToECDSA(cfg.BlockchainPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("erro chave privada: %v", err)
	}

	addr := common.HexToAddress(cfg.BlockchainContractAddr)
	instance, err := contract.NewContract(addr, client)
	if err != nil {
		return nil, fmt.Errorf("erro contrato: %v", err)
	}

	chainID, _ := client.NetworkID(context.Background())
	auth, _ := bind.NewKeyedTransactorWithChainID(pk, chainID)

	return &EthereumClient{
		client:   client,
		contract: instance,
		auth:     auth,
	}, nil
}

// GetTransactionCost calcula quanto foi gasto de fato (GasUsed * GasPrice).
func (e *EthereumClient) GetTransactionCost(ctx context.Context, txHashHex string) (uint64, *big.Int, float64, error) {
	txHash := common.HexToHash(txHashHex)

	// Aguarda mineração (polling simples) (dev only)
	time.Sleep(500 * time.Millisecond)

	receipt, err := e.client.TransactionReceipt(ctx, txHash)
	if err != nil {
		return 0, nil, 0, err
	}

	tx, _, err := e.client.TransactionByHash(ctx, txHash)
	if err != nil {
		return 0, nil, 0, err
	}

	gasUsed := receipt.GasUsed
	gasPrice := tx.GasPrice()
	costWei := new(big.Int).Mul(big.NewInt(int64(gasUsed)), gasPrice)

	fCost := new(big.Float).SetInt(costWei)
	fEth, _ := new(big.Float).Quo(fCost, big.NewFloat(1e18)).Float64()

	return gasUsed, gasPrice, fEth, nil
}

// RegisterConsortium registra um novo consórcio na blockchain.
func (e *EthereumClient) RegisterConsortium(ctx context.Context, consortiumID uuid.UUID, ownerHash string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	var hash32 [32]byte
	copy(hash32[:], common.FromHex(ownerHash))

	nonce, _ := e.client.PendingNonceAt(ctx, e.auth.From)
	e.auth.Nonce = big.NewInt(int64(nonce))
	e.auth.Context = ctx

	tx, err := e.contract.RegisterConsortium(e.auth, consortiumID, hash32)
	if err != nil {
		return "", err
	}
	return tx.Hash().Hex(), nil
}

// TransferConsortium transfere a propriedade do consórcio para um novo dono.
func (e *EthereumClient) TransferConsortium(ctx context.Context, consortiumID uuid.UUID, newOwnerHash string, metaHash string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	var newOwner32 [32]byte
	copy(newOwner32[:], common.FromHex(newOwnerHash))
	var meta32 [32]byte
	copy(meta32[:], common.FromHex(metaHash))

	nonce, _ := e.client.PendingNonceAt(ctx, e.auth.From)
	e.auth.Nonce = big.NewInt(int64(nonce))
	e.auth.Context = ctx

	tx, err := e.contract.TransferOwnership(e.auth, consortiumID, newOwner32, meta32)
	if err != nil {
		return "", err
	}
	return tx.Hash().Hex(), nil
}

// GetConsortiumHistory retorna o histórico de transferências de um consórcio.
func (e *EthereumClient) GetConsortiumHistory(ctx context.Context, consortiumID uuid.UUID) ([]models.HistoryRecord, error) {
	opts := &bind.CallOpts{Context: ctx}
	rawHistory, err := e.contract.GetHistory(opts, consortiumID)
	if err != nil {
		return nil, err
	}

	var history []models.HistoryRecord
	for _, record := range rawHistory {
		timestamp := time.Unix(record.Timestamp.Int64(), 0)
		prevOwner := common.Bytes2Hex(record.PreviousOwnerHash[:])
		meta := common.Bytes2Hex(record.TransactionMetaHash[:])

		history = append(history, models.HistoryRecord{
			Timestamp:         timestamp,
			PreviousOwnerHash: prevOwner,
			MetaHash:          meta,
			Action:            "Transferência",
		})
	}
	return history, nil
}

// GetConsortiumOwner retorna o hash do proprietário atual do consórcio.
func (e *EthereumClient) GetConsortiumOwner(ctx context.Context, consortiumID uuid.UUID) (string, error) {
	opts := &bind.CallOpts{Context: ctx}
	ownerHashBytes, err := e.contract.CurrentOwnerHash(opts, consortiumID)
	if err != nil {
		return "", err
	}
	return common.Bytes2Hex(ownerHashBytes[:]), nil
}
