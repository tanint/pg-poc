package handler

import (
	"net/http"
)

// handleMIT creates a Merchant Initiated Transaction charge against the default card.
func (h *Handler) handleMIT(w http.ResponseWriter, r *http.Request) {
	amount := r.FormValue("amount")
	if amount == "" {
		writeError(w, http.StatusBadRequest, "amount is required")
		return
	}

	result, err := h.Services.MIT.CreateMITCharge(r.Context(), amount)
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
