package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TransactionHistory funciona como um "Extrato Bancário" das ações na Blockchain.
type TransactionHistory struct {
	ID uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`

	UserID       uuid.UUID `gorm:"type:uuid" json:"user_id"`
	ConsortiumID uuid.UUID `gorm:"type:uuid" json:"consortium_id"`

	// Tipo: "REGISTRO" ou "TRANSFERENCIA"
	OperationType string `json:"operation_type"`
	TxHash        string `json:"tx_hash"`

	// Custos detalhados
	GasUsed   uint64  `json:"gas_used"`    // Quantidade de computação
	GasPrice  uint64  `json:"gas_price"`   // Preço por unidade (Wei)
	CostInEth float64 `json:"cost_in_eth"` // Custo Final (GasUsed * GasPrice)

	CreatedAt time.Time `json:"created_at"`
}

func (t *TransactionHistory) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return
}
