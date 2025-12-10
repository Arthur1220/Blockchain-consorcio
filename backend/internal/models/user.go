package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User representa um participante do sistema (Vendedor ou Comprador).
// No banco de dados, isso vira a tabela "users".
type User struct {
	// ID: Chave Primária (UUID v4).
	// gorm:"type:uuid" instrui o Postgres a usar o tipo nativo UUID em vez de string.
	ID uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`

	Name string `json:"name"`

	// Email: Usado como chave única para evitar duplicidade.
	Email string `gorm:"unique" json:"email"`

	// Password: Armazenamos a senha HASHEADA (nunca em texto puro).
	// json:"-" instrui o encoder JSON a ignorar esse campo.
	Password string `json:"-"`

	// WalletHash: A "Identidade Digital" na Blockchain.
	// DIDÁTICO: Em um app Web3 real (DApp), isso seria o endereço da carteira (ex: Metamask).
	// Nesta PoC, nós geramos um hash do e-mail para simular esse endereço.
	WalletHash string `json:"wallet_hash"`

	// CreatedAt: O GORM preenche automaticamente quando o registro é criado.
	CreatedAt int64 `gorm:"autoCreateTime"`
}

// BeforeCreate é um "Hook" do GORM.
// Ele roda automaticamente ANTES de qualquer inserção no banco.
// Garantimos aqui que, se o ID não foi informado, geramos um novo UUID v4.
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}
