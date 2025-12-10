package routes

import (
	"consorcio-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes mapeia URLs HTTP para funções Go.
func RegisterRoutes(r *gin.Engine, handler *handlers.APIHandler) {

	// Grupo Raiz (v1)
	api := r.Group("/api/v1")
	{
		// ==========================================
		// 🔓 ROTAS PÚBLICAS (Sem Auth)
		// ==========================================

		// Auth & Users
		api.POST("/users", handler.CreateUser)  // Cadastro
		api.POST("/users/login", handler.Login) // Login

		// Auditoria Pública (Qualquer um pode ver a verdade na blockchain)
		api.GET("/consortium/:id/audit", handler.Audit)
		api.GET("/consortium/:id/audit-trail", handler.GetAudit)
		api.GET("/consortium/:id/history", handler.GetHistory)

		// ==========================================
		// 🔒 ROTAS PRIVADAS (Requereriam Token JWT)
		// ==========================================
		// No futuro, adicionaríamos: authorized.Use(middleware.Auth())

		authorized := api.Group("/")
		{
			// Perfil & Busca
			authorized.GET("/users/search", handler.FindUser)
			authorized.GET("/users/:id/profile", handler.GetUserProfileByID)
			authorized.GET("/users/:id/consortiums", handler.ListUserAssets)
			authorized.GET("/users/:id/transactions", handler.ListUserTransactions)
			authorized.GET("/users/:id/offers", handler.ListOffers)

			// Gestão de Consórcios
			consortium := authorized.Group("/consortium")
			{
				consortium.POST("", handler.CreateConsortium) // Criar Novo
				consortium.GET("", handler.List)              // Listar Todos

				// Fluxo de Transferência (Máquina de Estados)
				consortium.POST("/:id/start-transfer", handler.StartTransfer)
				consortium.POST("/:id/confirm-payment", handler.ConfirmPayment)
				consortium.POST("/:id/finalize", handler.FinalizeTransfer)
				consortium.POST("/:id/cancel", handler.CancelTransfer)
			}
		}
	}
}
