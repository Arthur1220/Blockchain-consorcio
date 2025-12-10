package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Consortium representa o ativo digital (RWA - Real World Asset).
type Consortium struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Value       float64   `json:"value"`

	// Status controla o fluxo: PROCESSING -> ACTIVE -> WAITING_PAYMENT -> WAITING_CONFIRMATION -> TRANSFERRED
	Status string `json:"status"`

	// --- RELACIONAMENTOS ---

	// UserID: Dono Atual (Quem possui o bem agora)
	UserID uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	User   User      `gorm:"foreignKey:UserID;references:ID" json:"-"`

	// TargetUserID: Comprador Interessado (Preenchido durante a negociação)
	// É um ponteiro (*uuid.UUID) para permitir valor NULL no banco quando não há venda ativa.
	TargetUserID *uuid.UUID `gorm:"type:uuid" json:"target_user_id"`
	TargetUser   *User      `gorm:"foreignKey:TargetUserID;references:ID" json:"-"`

	// TxHash: Comprovante da última operação na Blockchain
	TxHash string `json:"tx_hash"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c *Consortium) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}

// --- DTOs (Data Transfer Objects) para Respostas da API ---

// HistoryRecord formata o log bruto da Blockchain
type HistoryRecord struct {
	Timestamp         time.Time `json:"timestamp"`
	PreviousOwnerHash string    `json:"previous_owner_hash"`
	MetaHash          string    `json:"meta_hash"`
	Action            string    `json:"action"`
}

// AuditResponse combina estado atual + histórico
type AuditResponse struct {
	CurrentOwnerHash string          `json:"current_owner_hash_on_chain"`
	History          []HistoryRecord `json:"history"`
}
