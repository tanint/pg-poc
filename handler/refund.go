package handler

import (
	"net/http"
)

// handleRefund creates a full or partial refund on a charge.
func (h *Handler) handleRefund(w http.ResponseWriter, r *http.Request) {
	chargeID := r.FormValue("charge_id")
	amount := r.FormValue("amount")

	if chargeID == "" {
		writeError(w, http.StatusBadRequest, "charge_id is required")
		return
	}

	result, err := h.Services.Refund.CreateRefund(r.Context(), chargeID, amount)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	response := map[string]any{
		"refund": map[string]any{
			"id":       result.Refund.ID,
			"amount":   result.Refund.Amount,
			"status":   result.Refund.Status,
			"voided":   result.Refund.Voided,
			"currency": result.Refund.Currency,
		},
	}

	if result.Charge != nil {
		response["charge"] = map[string]any{
			"id":              result.Charge.ID,
			"amount":          result.Charge.Amount,
			"refunded_amount": result.Charge.RefundedAmount,
			"refundable":      result.Charge.Refundable,
			"status":          result.Charge.Status,
		}
	}

	writeJSON(w, http.StatusOK, response)
}

// handleCharges returns the list of charges from state.
func (h *Handler) handleCharges(w http.ResponseWriter, r *http.Request) {
	charges := h.Services.Refund.GetCharges()
	writeJSON(w, http.StatusOK, charges)
}
