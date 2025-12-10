package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config centraliza todas as variáveis de ambiente do sistema.
type Config struct {
	Port                   string
	DatabaseURL            string
	BlockchainNodeURL      string
	BlockchainContractAddr string
	BlockchainPrivateKey   string
}

// LoadConfig lê o arquivo .env (se existir) e carrega as variáveis do sistema.
func LoadConfig() (*Config, error) {
	// Tenta carregar o arquivo .env. Se não existir (ex: produção via Docker envs),
	// o erro é ignorado e o sistema tenta ler direto das variáveis de ambiente.
	_ = godotenv.Load()

	cfg := &Config{
		Port:                   getEnv("PORT", "8080"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		BlockchainNodeURL:      os.Getenv("BLOCKCHAIN_NODE_URL"),
		BlockchainContractAddr: os.Getenv("BLOCKCHAIN_CONTRACT_ADDRESS"),
		BlockchainPrivateKey:   os.Getenv("BLOCKCHAIN_PRIVATE_KEY"),
	}

	// Validação de campos obrigatórios para evitar falhas silenciosas
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL é obrigatória")
	}
	if cfg.BlockchainContractAddr == "" {
		return nil, fmt.Errorf("BLOCKCHAIN_CONTRACT_ADDRESS é obrigatória")
	}
	if cfg.BlockchainPrivateKey == "" {
		return nil, fmt.Errorf("BLOCKCHAIN_PRIVATE_KEY é obrigatória")
	}

	return cfg, nil
}

// getEnv busca uma variável ou retorna um valor padrão (fallback)
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
