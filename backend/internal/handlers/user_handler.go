package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Estrutura de requisição para criação de usuário
type CreateUserReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// Estrutura de requisição para login
type LoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// CreateUser lida com a criação de um novo usuário.
func (h *APIHandler) CreateUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.service.CreateUser(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

// Login lida com a autenticação do usuário.
func (h *APIHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// FindUser lida com a busca de um usuário pelo email.
func (h *APIHandler) FindUser(c *gin.Context) {
	email := c.Query("email")
	user, err := h.service.GetUserProfile(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// GetUserProfileByID lida com a obtenção do perfil público de um usuário pelo ID.
func (h *APIHandler) GetUserProfileByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "ID inválido"})
		return
	}
	user, err := h.service.GetPublicProfileByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Usuário não encontrado"})
		return
	}
	// Retorna apenas dados seguros
	c.JSON(http.StatusOK, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

// ListUserAssets lida com a listagem dos bens de um usuário específico.
func (h *APIHandler) ListUserAssets(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	list, _ := h.service.ListUserConsortiums(c.Request.Context(), id)
	c.JSON(http.StatusOK, list)
}

// ListUserTransactions lida com a listagem das transações de um usuário específico.
func (h *APIHandler) ListUserTransactions(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	list, _ := h.service.GetUserExtract(c.Request.Context(), id)
	c.JSON(http.StatusOK, list)
}
