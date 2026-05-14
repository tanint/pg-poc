package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

const webhookFile = "webhooks.json"

// WebhookEvent represents a received webhook event.
type WebhookEvent struct {
	ID         string    `json:"id"`
	EventType  string    `json:"event_type"`
	ReceivedAt time.Time `json:"received_at"`
	Verified   bool      `json:"verified"`
	Payload    any       `json:"payload"`
}

// WebhookStore holds webhook events and persists them to a JSON file.
type WebhookStore struct {
	mu     sync.RWMutex
	events []WebhookEvent
}

func NewWebhookStore() *WebhookStore {
	ws := &WebhookStore{
		events: make([]WebhookEvent, 0),
	}
	ws.load()
	return ws
}

func (ws *WebhookStore) Add(event WebhookEvent) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.events = append([]WebhookEvent{event}, ws.events...)
	if len(ws.events) > 100 {
		ws.events = ws.events[:100]
	}
	ws.save()
}

func (ws *WebhookStore) GetAll() []WebhookEvent {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	events := make([]WebhookEvent, len(ws.events))
	copy(events, ws.events)
	return events
}

func (ws *WebhookStore) load() {
	data, err := os.ReadFile(webhookFile)
	if err != nil {
		return
	}
	json.Unmarshal(data, &ws.events)
}

func (ws *WebhookStore) save() {
	data, err := json.MarshalIndent(ws.events, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(webhookFile, data, 0644)
}

// handleWebhook receives Omise webhook events and verifies them via API lookup.
func (h *Handler) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Webhook: failed to read body: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Parse event payload
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("Webhook: failed to parse JSON: %v", err)
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	eventKey := getStr(payload, "key")
	eventID := getStr(payload, "id")

	// Event Verification: verify by fetching the charge from the API
	verified := false
	if data, ok := payload["data"].(map[string]any); ok {
		if objectType := getStr(data, "object"); objectType == "charge" {
			chargeID := getStr(data, "id")
			if chargeID != "" {
				charge, err := h.Services.Charge.GetChargeStatus(r.Context(), chargeID)
				if err == nil && charge.Status != "" {
					verified = true
				}
			}
		}
	}

	verifyStatus := "⚠️ unverified"
	if verified {
		verifyStatus = "✅ verified via API"
	}
	log.Printf("Webhook received: %s (%s) [%s]", eventKey, eventID, verifyStatus)

	h.Webhooks.Add(WebhookEvent{
		ID:         eventID,
		EventType:  eventKey,
		ReceivedAt: time.Now(),
		Verified:   verified,
		Payload:    payload,
	})

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
}

// handleWebhookEvents returns stored webhook events for the UI.
func (h *Handler) handleWebhookEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Webhooks.GetAll())
}

func getStr(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
