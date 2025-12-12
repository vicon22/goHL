package handlers

import (
	"go-microservice/services"
	"go-microservice/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type IntegrationHandler struct {
	integrationService *services.IntegrationService
}

func NewIntegrationHandler(integrationService *services.IntegrationService) *IntegrationHandler {
	return &IntegrationHandler{
		integrationService: integrationService,
	}
}

func (h *IntegrationHandler) GetUserFromStorage(w http.ResponseWriter, r *http.Request) {
	if h.integrationService == nil {
		http.Error(w, "Integration service not available", http.StatusServiceUnavailable)
		return
	}

	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	data, err := h.integrationService.GetUserFromStorage(userID)
	if err != nil {
		utils.HandleError(err, "Failed to get user from storage")
		http.Error(w, "Failed to retrieve user data from storage", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

