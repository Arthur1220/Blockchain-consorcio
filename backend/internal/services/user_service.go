package services

import (
	"consorcio-api/internal/models"
	"context"
	"errors"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser cria usuário com hash de senha e carteira virtual.
func (s *ConsortiumService) CreateUser(ctx context.Context, name, email, password string) (*models.User, error) {
	log.Printf("👤 [Service] Novo registro: %s", email)

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Simula criação de carteira usando hash do email
	walletHash := crypto.Keccak256Hash([]byte(email)).Hex()

	user := &models.User{
		Name:       name,
		Email:      email,
		Password:   string(hashedPass),
		WalletHash: walletHash,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login valida credenciais.
func (s *ConsortiumService) Login(ctx context.Context, email, password string) (*models.User, error) {
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("usuário não encontrado")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("senha incorreta")
	}

	return user, nil
}

// GetUserProfile busca perfil por email.
func (s *ConsortiumService) GetUserProfile(ctx context.Context, email string) (*models.User, error) {
	return s.repo.FindUserByEmail(ctx, email)
}

// GetPublicProfileByID busca perfil por ID (para mostrar no modal de venda).
func (s *ConsortiumService) GetPublicProfileByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.repo.FindUserByID(ctx, id)
}
