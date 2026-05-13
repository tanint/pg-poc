package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"omise-poc/config"
	"omise-poc/handler"
	"omise-poc/omise"
	"omise-poc/service"
	"omise-poc/store"
)

func main() {
	cfg := config.Load()

	// Initialize Omise client
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	client := omise.NewClient(omise.ClientConfig{
		PublicKey: cfg.PublicKey,
		SecretKey: cfg.SecretKey,
		Logger:    logger,
	})

	// Verify connectivity
	log.Println("Verifying Omise API connectivity...")
	account, err := client.GetAccount(context.Background())
	if err != nil {
		log.Fatalf("Failed to connect to Omise: %v", err)
	}
	log.Printf("Connected to Omise account: %s (%s)", account.Email, account.ID)

	// Initialize state store
	st := store.New()
	log.Printf("State loaded (customer: %s, charges: %d)", st.GetCustomerID(), len(st.GetCharges()))

	// Initialize services
	services := &handler.Services{
		Charge: service.NewChargeService(cfg, client, st),
		MIT:    service.NewMITService(client, st),
		Refund: service.NewRefundService(client, st),
		Cards:  service.NewCardService(client, st),
	}

	// Set up HTTP handlers
	h := handler.New(cfg, services, st)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("Server starting on :%s", cfg.Port)
	log.Printf("Base URL: %s", cfg.BaseURL)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
