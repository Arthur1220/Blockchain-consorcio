package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"consorcio-api/internal/api/routes"
	"consorcio-api/internal/blockchain"
	"consorcio-api/internal/config"
	"consorcio-api/internal/db"
	"consorcio-api/internal/handlers"
	"consorcio-api/internal/repository"
	"consorcio-api/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// main é a "Composition Root" (Raiz de Composição).
func main() {
	log.Println("🔥 [Main] Inicializando sistema Consórcio Blockchain...")

	// 1. Configuração
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Erro fatal ao carregar configuração (.env): %v", err)
	}

	// 2. Infraestrutura
	database := db.InitDB(cfg.DatabaseURL)

	ethClient, err := blockchain.InitClient(cfg)
	if err != nil {
		log.Fatalf("❌ Erro fatal ao conectar na Blockchain: %v", err)
	}

	// 3. Injeção de Dependência
	repo := repository.NewConsortiumRepository(database)
	service := services.NewConsortiumService(repo, ethClient)
	handler := handlers.NewAPIHandler(service)

	// 4. Servidor HTTP
	r := gin.Default()

	// CORS: Permite que o Frontend (Vue.js) acesse a API
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-User-ID"}, // Adicionei X-User-ID
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rotas
	routes.RegisterRoutes(r, handler)

	// Configuração do Servidor com Timeouts (Segurança)
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second, // Blockchain pode demorar, aumentamos o write
	}

	// Inicia o servidor em uma Goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Falha crítica no servidor HTTP: %v", err)
		}
	}()

	log.Printf("🚀 [Main] API pronta em http://localhost:%s/api/v1", cfg.Port)

	// 5. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("⚙️ [Main] Recebido sinal de desligamento...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // 10s para terminar txs pendentes
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Erro ao forçar desligamento: %v", err)
	}

	log.Println("✅ [Main] Servidor desligado com segurança.")
}
