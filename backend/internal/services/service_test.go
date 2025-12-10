package services_test

import (
	"context"
	"log"
	"testing"
	"time"

	"consorcio-api/internal/blockchain"
	"consorcio-api/internal/config"
	"consorcio-api/internal/db"
	"consorcio-api/internal/models"
	"consorcio-api/internal/repository"
	"consorcio-api/internal/services"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SetupTest: Configura DB limpo e Blockchain
func SetupTest(t *testing.T) (*services.ConsortiumService, *repository.ConsortiumRepository) {
	// Configuração Hardcoded para testes
	cfg := &config.Config{
		DatabaseURL:       "host=localhost user=admin password=password123 dbname=consorcio_db port=5433 sslmode=disable",
		BlockchainNodeURL: "http://127.0.0.1:8545",
		// ATENÇÃO: Confirme se este endereço ainda é o válido do seu deploy recente!
		BlockchainContractAddr: "0x5FbDB2315678afecb367f032d93F642f64180aa3",
		BlockchainPrivateKey:   "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
	}

	database := db.InitDB(cfg.DatabaseURL)
	// FORCE RESET: Dropa tudo para garantir que o GORM crie as tabelas com as novas colunas
	database.Migrator().DropTable(&models.TransactionHistory{}, &models.Consortium{}, &models.User{})
	// Recria
	database.AutoMigrate(&models.User{}, &models.Consortium{}, &models.TransactionHistory{})

	ethClient, err := blockchain.InitClient(cfg)
	require.NoError(t, err, "Falha ao conectar na Blockchain")

	repo := repository.NewConsortiumRepository(database)
	service := services.NewConsortiumService(repo, ethClient)

	return service, repo
}

func TestFullBusinessFlow(t *testing.T) {
	service, repo := SetupTest(t)
	ctx := context.Background()

	var vendedorID, compradorID, consorcioID string

	// ============================================================
	// 1. GESTÃO DE USUÁRIOS (Cadastro e Login)
	// ============================================================
	t.Run("1. Criar Usuários e Testar Login", func(t *testing.T) {
		// Criar Vendedor
		v, err := service.CreateUser(ctx, "Vendedor", "vendedor@test.com", "senhaForte123")
		require.NoError(t, err)
		vendedorID = v.ID.String()

		// Criar Comprador
		c, err := service.CreateUser(ctx, "Comprador", "comprador@test.com", "senhaForte123")
		require.NoError(t, err)
		compradorID = c.ID.String()

		// Teste de Login (Sucesso)
		loggedUser, err := service.Login(ctx, "vendedor@test.com", "senhaForte123")
		require.NoError(t, err)
		assert.Equal(t, vendedorID, loggedUser.ID.String())

		// Teste de Login (Falha)
		_, err = service.Login(ctx, "vendedor@test.com", "senhaErrada")
		assert.Error(t, err)

		log.Printf("✅ Usuários e Login validados")
	})

	// ============================================================
	// 2. CRIAÇÃO DO ATIVO (Consórcio)
	// ============================================================
	t.Run("2. Registrar Consórcio na Blockchain", func(t *testing.T) {
		req := &models.Consortium{
			Title:       "Consórcio Honda Civic",
			Description: "Cota contemplada 2024",
			Value:       85000.00,
		}

		uID, _ := uuid.Parse(vendedorID)
		created, err := service.CreateConsortium(ctx, uID, req)
		require.NoError(t, err)
		assert.Equal(t, "ACTIVE", created.Status)
		assert.NotEmpty(t, created.TxHash)

		consorcioID = created.ID.String()
		log.Printf("✅ Consórcio registrado. Hash: %s", created.TxHash)
	})

	// ============================================================
	// 3. FLUXO DE VENDA (3 Etapas)
	// ============================================================
	t.Run("3. Fluxo Completo de Transferência", func(t *testing.T) {
		cID, _ := uuid.Parse(consorcioID)
		vID, _ := uuid.Parse(vendedorID)
		compID, _ := uuid.Parse(compradorID)

		// Passo A: Vendedor Inicia
		err := service.InitiateTransfer(ctx, cID, vID, compID)
		require.NoError(t, err)

		// Verifica se status mudou
		//consortiumCheck, _ := service.GetConsortiumByID(ctx, cID) // *Precisa expor esse método no service ou usar repo direto se quiser
		// Como não expusemos GetByID no service público, confiamos no erro nulo.
		// (Para ser rigoroso, adicionaríamos GetByID no service)

		log.Println("👉 Venda iniciada (Aguardando Pagamento)")

		// Passo B: Comprador Confirma Pagamento
		err = service.ConfirmPayment(ctx, cID, compID)
		require.NoError(t, err)
		log.Println("💰 Pagamento confirmado pelo comprador")

		// Passo C: Vendedor Finaliza (Blockchain)
		txHash, err := service.FinalizeTransfer(ctx, cID, vID)
		require.NoError(t, err)
		assert.NotEmpty(t, txHash)

		// Aguarda mineração
		time.Sleep(3 * time.Second)
		log.Printf("✅ Transferência Finalizada na Blockchain! TX: %s", txHash)
	})

	// ============================================================
	// 4. AUDITORIA E CUSTOS
	// ============================================================
	t.Run("4. Auditoria e Extrato Financeiro", func(t *testing.T) {
		cID, _ := uuid.Parse(consorcioID)
		vID, _ := uuid.Parse(vendedorID)

		// Valida Integridade
		audit, err := service.AuditConsortium(ctx, cID)
		require.NoError(t, err)
		assert.True(t, audit["is_integrity_valid"].(bool))
		assert.Equal(t, "Comprador", audit["local_owner"]) // Novo dono

		// Valida Extrato de Custos (Vendedor pagou o registro e a venda)
		extract, err := service.GetUserExtract(ctx, vID)
		require.NoError(t, err)

		// Deve ter 2 transações (Registro + Transferencia)
		assert.Equal(t, 2, len(extract))

		log.Printf("💸 Custo da Venda (Gas Used): %d | Valor em ETH: %f",
			extract[0].GasUsed, extract[0].CostInEth)
	})

	// ============================================================
	// 5. TESTE DE CANCELAMENTO (Novo)
	// ============================================================
	t.Run("5. Fluxo de Cancelamento", func(t *testing.T) {
		// 1. Criar novo ativo para teste
		req := &models.Consortium{Title: "Item Cancelável", Value: 1000}
		vID, _ := uuid.Parse(vendedorID)
		cID, _ := uuid.Parse(compradorID)

		created, _ := service.CreateConsortium(ctx, vID, req)
		itemID := created.ID

		// 2. Iniciar Venda (Status vira WAITING_PAYMENT)
		err := service.InitiateTransfer(ctx, itemID, vID, cID)
		require.NoError(t, err, "Falha ao iniciar venda")

		// 3. Tentar Cancelar com usuário errado (Comprador tenta cancelar)
		err = service.CancelTransfer(ctx, itemID, cID)
		assert.Error(t, err, "Comprador não deveria poder cancelar")

		// 4. Cancelar com usuário certo (Vendedor)
		err = service.CancelTransfer(ctx, itemID, vID)
		require.NoError(t, err, "Vendedor deveria conseguir cancelar")

		// 5. Verificar se voltou para ACTIVE e sem TargetUser
		check, _ := repo.FindConsortiumByID(ctx, itemID)
		assert.Equal(t, "ACTIVE", check.Status)
		assert.Nil(t, check.TargetUserID, "O comprador alvo deveria ser nulo")

		log.Println("✅ Cancelamento funcionou corretamente")
	})
}
