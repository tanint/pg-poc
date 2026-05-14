package handler

import (
	"net/http"
	"omise-poc/service"
)

// handleCharge creates a CIT charge using either a new token or a saved card.
func (h *Handler) handleCharge(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")
	cardID := r.FormValue("card_id")
	amount := r.FormValue("amount")

	if amount == "" {
		writeError(w, http.StatusBadRequest, "amount is required")
		return
	}
	if token == "" && cardID == "" {
		writeError(w, http.StatusBadRequest, "token or card_id is required")
		return
	}

	var result *service.ChargeResult
	var err error

	if token != "" {
		result, err = h.Services.Charge.ChargeWithToken(r.Context(), token, amount)
	} else {
		result, err = h.Services.Charge.ChargeWithCard(r.Context(), cardID, amount)
	}

	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"charge_id":       result.ChargeID,
		"status":          result.Status,
		"authorize_uri":   result.AuthorizeURI,
		"failure_code":    result.FailureCode,
		"failure_message": result.FailureMessage,
	})
}

// handleChargeStatus polls a charge's current status.
func (h *Handler) handleChargeStatus(w http.ResponseWriter, r *http.Request) {
	chargeID := r.URL.Query().Get("id")
	if chargeID == "" {
		writeError(w, http.StatusBadRequest, "id parameter required")
		return
	}

	result, err := h.Services.Charge.GetChargeStatus(r.Context(), chargeID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	var cardInfo map[string]any
	if result.Card != nil {
		cardInfo = map[string]any{
			"last_digits":      result.Card.LastDigits,
			"brand":            result.Card.Brand,
			"expiration_month": result.Card.ExpirationMonth,
			"expiration_year":  result.Card.ExpirationYear,
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"charge_id":       result.ChargeID,
		"status":          result.Status,
		"failure_code":    result.FailureCode,
		"failure_message": result.FailureMessage,
		"authorize_uri":   result.AuthorizeURI,
		"card":            cardInfo,
		"amount":          result.Amount,
		"currency":        result.Currency,
	})
}
