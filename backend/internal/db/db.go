package db

import (
	"log"

	"consorcio-api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDB agora recebe a string de conexão (DSN) vinda do Config, não mais hardcoded.
func InitDB(connectionString string) *gorm.DB {
	log.Println("🔌 [DB] Tentando conectar ao PostgreSQL via GORM...")

	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Falha fatal ao conectar no Postgres: %v", err)
	}

	log.Println("🛠️ [DB] Rodando migrações (Sync de Schemas)...")
	log.Println("✅ [DB] Conexão estabelecida com sucesso!")

	// Adicionei TransactionHistory aqui.
	// O AutoMigrate cria tabelas, colunas faltantes e índices.
	err = db.AutoMigrate(
		&models.User{},
		&models.Consortium{},
		&models.TransactionHistory{},
	)
	if err != nil {
		log.Fatalf("❌ Falha na migração: %v", err)
	}

	log.Println("✅ [DB] Tabelas 'users', 'consortia' e 'transaction_histories' sincronizadas!")

	return db
}
