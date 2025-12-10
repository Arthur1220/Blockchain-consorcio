package handlers

import (
	"consorcio-api/internal/services"
)

// APIHandler agrupa todos os controladores HTTP.
type APIHandler struct {
	service *services.ConsortiumService
}

// NewAPIHandler cria o handler injetando o serviço.
func NewAPIHandler(service *services.ConsortiumService) *APIHandler {
	return &APIHandler{service: service}
}
