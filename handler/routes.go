package handler

import (
	"encoding/json"
	"net/http"

	"omise-poc/config"
	"omise-poc/service"
	"omise-poc/store"
)

// Services groups all service-layer dependencies.
type Services struct {
	Charge   *service.ChargeService
	MIT      *service.MITService
	Refund   *service.RefundService
	Cards    *service.CardService
	Customer *service.CustomerService
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	Config   config.Config
	Services *Services
	Store    *store.Store
	Webhooks *WebhookStore
}

func New(cfg config.Config, services *Services, st *store.Store) *Handler {
	return &Handler{
		Config:   cfg,
		Services: services,
		Store:    st,
		Webhooks: NewWebhookStore(),
	}
}

// RegisterRoutes sets up all HTTP routes using Go 1.22+ method patterns.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Static files with no-cache headers
	staticFS := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", noCacheMiddleware(http.StripPrefix("/static/", staticFS)))

	// Page routes
	mux.HandleFunc("GET /{$}", serveFile("static/checkout.html"))
	mux.HandleFunc("GET /cards", serveFile("static/cards.html"))
	mux.HandleFunc("GET /mit", serveFile("static/mit.html"))
	mux.HandleFunc("GET /refund", serveFile("static/refund.html"))
	mux.HandleFunc("GET /webhooks", serveFile("static/webhooks.html"))
	mux.HandleFunc("GET /customers", serveFile("static/customers.html"))
	mux.HandleFunc("GET /result", serveFile("static/result.html"))

	// API routes
	mux.HandleFunc("GET /api/config", h.handleConfig)
	mux.HandleFunc("GET /api/state", h.handleState)
	mux.HandleFunc("POST /api/charge", h.handleCharge)
	mux.HandleFunc("GET /api/charge/status", h.handleChargeStatus)
	mux.HandleFunc("POST /api/mit", h.handleMIT)
	mux.HandleFunc("POST /api/refund", h.handleRefund)
	mux.HandleFunc("GET /api/charges", h.handleCharges)
	mux.HandleFunc("GET /api/cards", h.handleGetCards)
	mux.HandleFunc("POST /api/cards", h.handleAddCard)
	mux.HandleFunc("DELETE /api/cards/{cardID}", h.handleDeleteCard)
	mux.HandleFunc("PATCH /api/cards/{cardID}/default", h.handleSetDefaultCard)
	mux.HandleFunc("POST /api/webhook", h.handleWebhook)
	mux.HandleFunc("GET /api/webhook/events", h.handleWebhookEvents)
	mux.HandleFunc("GET /api/customers", h.handleListCustomers)
	mux.HandleFunc("GET /api/customers/{customerID}", h.handleGetCustomer)
	mux.HandleFunc("PATCH /api/customers/{customerID}", h.handleUpdateCustomer)
}

// handleConfig returns the public key for Omise.js (never expose secret key).
func (h *Handler) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"public_key": h.Config.PublicKey,
	})
}

// handleState returns current state (for debugging).
func (h *Handler) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.GetState())
}

// --- Helpers ---

func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// noCacheMiddleware sets headers to prevent browser caching of static files.
func noCacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		next.ServeHTTP(w, r)
	})
}
