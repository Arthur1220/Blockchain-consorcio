package handlers

import (
	"consorcio-api/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Request para criar consórcio
type CreateConsortiumReq struct {
	UserID      string  `json:"user_id" binding:"required"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Value       float64 `json:"value" binding:"required"`
}

// Request para iniciar a transferência
type StartTransferReq struct {
	BuyerID string `json:"buyer_id" binding:"required"`
}

// Request para confirmar pagamento
type FinalizeReq struct {
	OwnerID string `json:"owner_id" binding:"required"`
}

// Request para confirmar pagamento
func (h *APIHandler) CreateConsortium(c *gin.Context) {
	var req CreateConsortiumReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de usuário inválido"})
		return
	}

	model := &models.Consortium{Title: req.Title, Description: req.Description, Value: req.Value}

	created, err := h.service.CreateConsortium(c.Request.Context(), userID, model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, created)
}

// Listar todos os consórcios
func (h *APIHandler) List(c *gin.Context) {
	list, _ := h.service.ListAll(c.Request.Context())
	c.JSON(http.StatusOK, list)
}

// Listar ofertas recebidas para um usuário
func (h *APIHandler) ListOffers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	list, _ := h.service.ListIncomingOffers(c.Request.Context(), id)
	c.JSON(http.StatusOK, list)
}

// --- FLUXO DE VENDA ---

// Iniciar a transferência de um consórcio
func (h *APIHandler) StartTransfer(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))

	var req StartTransferReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ownerID, _ := uuid.Parse(c.GetHeader("X-User-ID"))
	buyerID, _ := uuid.Parse(req.BuyerID)

	if err := h.service.InitiateTransfer(c.Request.Context(), id, ownerID, buyerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Venda iniciada"})
}

// Confirmar o pagamento de um consórcio
func (h *APIHandler) ConfirmPayment(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	buyerID, _ := uuid.Parse(c.GetHeader("X-User-ID"))

	if err := h.service.ConfirmPayment(c.Request.Context(), id, buyerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pagamento confirmado"})
}

// Finalizar a transferência
func (h *APIHandler) FinalizeTransfer(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	ownerID, _ := uuid.Parse(c.GetHeader("X-User-ID"))

	tx, err := h.service.FinalizeTransfer(c.Request.Context(), id, ownerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Transferido!", "tx_hash": tx})
}

// Cancelar a transferência
func (h *APIHandler) CancelTransfer(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	ownerID, _ := uuid.Parse(c.GetHeader("X-User-ID"))

	if err := h.service.CancelTransfer(c.Request.Context(), id, ownerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Negociação cancelada."})
}
