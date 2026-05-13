package handler

import (
	"net/http"
)

// handleGetCards fetches cards from Omise for the current customer.
func (h *Handler) handleGetCards(w http.ResponseWriter, r *http.Request) {
	result, err := h.Services.Cards.ListCards(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleAddCard attaches a new card token to the existing customer.
func (h *Handler) handleAddCard(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")
	if token == "" {
		writeError(w, http.StatusBadRequest, "token is required")
		return
	}

	defaultCard, err := h.Services.Cards.AddCard(r.Context(), token)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":      true,
		"default_card": defaultCard,
	})
}

// handleDeleteCard removes a card from the customer.
func (h *Handler) handleDeleteCard(w http.ResponseWriter, r *http.Request) {
	cardID := r.PathValue("cardID")
	if cardID == "" {
		writeError(w, http.StatusBadRequest, "card ID required")
		return
	}

	result, err := h.Services.Cards.DeleteCard(r.Context(), cardID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// handleSetDefaultCard sets a card as the default for the customer.
func (h *Handler) handleSetDefaultCard(w http.ResponseWriter, r *http.Request) {
	cardID := r.PathValue("cardID")
	if cardID == "" {
		writeError(w, http.StatusBadRequest, "card ID required")
		return
	}

	defaultCard, err := h.Services.Cards.SetDefaultCard(r.Context(), cardID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":      true,
		"default_card": defaultCard,
	})
}
