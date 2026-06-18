package handler

import (
	"encoding/json"
	"net/http"
)

// handleListCustomers returns all customers from Omise.
func (h *Handler) handleListCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := h.Services.Customer.ListCustomers(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, customers)
}

// handleGetCustomer returns a single customer's details.
func (h *Handler) handleGetCustomer(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("customerID")
	if customerID == "" {
		writeError(w, http.StatusBadRequest, "customer ID required")
		return
	}

	customer, err := h.Services.Customer.GetCustomer(r.Context(), customerID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, customer)
}

// handleUpdateCustomer updates a customer's email, description, and metadata.
func (h *Handler) handleUpdateCustomer(w http.ResponseWriter, r *http.Request) {
	customerID := r.PathValue("customerID")
	if customerID == "" {
		writeError(w, http.StatusBadRequest, "customer ID required")
		return
	}

	var body struct {
		Email       string         `json:"email"`
		Description string         `json:"description"`
		Metadata    map[string]any `json:"metadata"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	// Convert metadata to map[string]interface{}
	var metadata map[string]interface{}
	if body.Metadata != nil {
		metadata = make(map[string]interface{}, len(body.Metadata))
		for k, v := range body.Metadata {
			metadata[k] = v
		}
	}

	customer, err := h.Services.Customer.UpdateCustomer(r.Context(), customerID, body.Email, body.Description, metadata)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, customer)
}
