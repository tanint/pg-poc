package main

import (
	"log"
	"net/http"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

	"omise-poc/config"
	"omise-poc/handler"
	"omise-poc/service"
	"omise-poc/store"
)

func main() {
	cfg := config.Load()

	// Initialize Omise SDK client
	client, err := omise.NewClient(cfg.PublicKey, cfg.SecretKey)
	if err != nil {
		log.Fatalf("Failed to create Omise client: %v", err)
	}

	// Verify connectivity
	log.Println("Verifying Omise API connectivity...")
	account := &omise.Account{}
	if err := client.Do(account, &operations.RetrieveAccount{}); err != nil {
		log.Fatalf("Failed to connect to Omise: %v", err)
	}
	log.Printf("Connected to Omise account: %s (%s)", account.Email, account.ID)

	// Initialize state store
	st := store.New()
	log.Printf("State loaded (customer: %s, charges: %d)", st.GetCustomerID(), len(st.GetCharges()))

	// Initialize services
	services := &handler.Services{
		Charge:   service.NewChargeService(cfg, client, st),
		MIT:      service.NewMITService(client, st),
		Refund:   service.NewRefundService(client, st),
		Cards:    service.NewCardService(client, st),
		Customer: service.NewCustomerService(client, st),
	}

	// Set up HTTP handlers
	h := handler.New(cfg, services, st)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("Server starting on :%s", cfg.Port)
	log.Printf("Base URL: %s", cfg.BaseURL)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
