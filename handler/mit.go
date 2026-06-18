package handler

import (
	"net/http"
)

// handleMIT creates a Merchant Initiated Transaction charge against a selected card.
func (h *Handler) handleMIT(w http.ResponseWriter, r *http.Request) {
	amount := r.FormValue("amount")
	if amount == "" {
		writeError(w, http.StatusBadRequest, "amount is required")
		return
	}
	cardID := r.FormValue("card") // optional: specific card to charge

	result, err := h.Services.MIT.CreateMITCharge(r.Context(), amount, cardID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"charge_id":       result.ChargeID,
		"status":          result.Status,
		"failure_code":    result.FailureCode,
		"failure_message": result.FailureMessage,
		"authorize_uri":   result.AuthorizeURI,
		"amount":          result.Amount,
		"first_charge":    result.FirstCharge,
	})
}
