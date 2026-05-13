package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"omise-poc/config"
	"omise-poc/omise"
	"omise-poc/store"
)

// ChargeResult holds the result of a CIT charge creation.
type ChargeResult struct {
	ChargeID       string
	Status         string
	AuthorizeURI   string
	FailureCode    string
	FailureMessage string
}

// ChargeStatusResult holds the polled status of a charge.
type ChargeStatusResult struct {
	ChargeID       string
	Status         string
	FailureCode    string
	FailureMessage string
	AuthorizeURI   string
	Amount         float64
	Currency       string
	Card           *CardInfo
}

// CardInfo holds card details from a charge.
type CardInfo struct {
	LastDigits      string
	Brand           string
	ExpirationMonth float64
	ExpirationYear  float64
}

// ChargeService handles CIT charge business logic.
type ChargeService struct {
	cfg   config.Config
	omise *omise.Client
	store *store.Store
}

func NewChargeService(cfg config.Config, client *omise.Client, st *store.Store) *ChargeService {
	return &ChargeService{cfg: cfg, omise: client, store: st}
}

// CreateCITCharge orchestrates: create/reuse customer → attach card → create CIT charge.
// Either token (new card) or cardID (existing saved card) must be provided.
func (s *ChargeService) CreateCITCharge(ctx context.Context, token, cardID, amount string) (*ChargeResult, error) {
	var customerID string
	var err error

	if token != "" {
		// New card flow: ensure customer exists and attach the card
		customerID, err = s.ensureCustomerWithCard(ctx, token)
		if err != nil {
			return nil, err
		}
	} else {
		// Saved card flow: customer must already exist
		customerID = s.store.GetCustomerID()
		if customerID == "" {
			return nil, fmt.Errorf("no customer found — cannot charge saved card")
		}
	}

	log.Printf("Creating CIT charge: amount=%s, customer=%s, card=%s", amount, customerID, cardID)

	params := omise.ChargeParams{
		Customer:             customerID,
		Amount:               amount,
		Currency:             "THB",
		Capture:              true,
		ReturnURI:            s.cfg.BaseURL + "/result",
		TransactionIndicator: "CIT",
	}
	if cardID != "" {
		params.Card = cardID
	}

	charge, err := s.omise.CreateCharge(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create charge failed: %w", err)
	}

	s.store.AddCharge(store.Charge{
		ID:        charge.ID,
		Amount:    int(charge.Amount),
		Type:      "CIT",
		Status:    charge.Status,
		CreatedAt: time.Now(),
	})

	// Store as first charge if this is the first successful CIT
	if charge.Status == "successful" {
		s.store.SetFirstCITChargeID(charge.ID)
	}

	log.Printf("Charge created: %s (status=%s)", charge.ID, charge.Status)

	return &ChargeResult{
		ChargeID:       charge.ID,
		Status:         charge.Status,
		AuthorizeURI:   charge.AuthorizeURI,
		FailureCode:    charge.FailureCode,
		FailureMessage: charge.FailureMessage,
	}, nil
}

// GetChargeStatus fetches and returns the current status of a charge.
func (s *ChargeService) GetChargeStatus(ctx context.Context, chargeID string) (*ChargeStatusResult, error) {
	charge, err := s.omise.GetCharge(ctx, chargeID)
	if err != nil {
		return nil, fmt.Errorf("get charge failed: %w", err)
	}

	s.store.UpdateChargeStatus(chargeID, charge.Status)

	// If this is a CIT that just became successful, store as first charge
	if charge.Status == "successful" {
		charges := s.store.GetCharges()
		for _, c := range charges {
			if c.ID == chargeID && c.Type == "CIT" {
				s.store.SetFirstCITChargeID(chargeID)
				break
			}
		}
	}

	result := &ChargeStatusResult{
		ChargeID:       charge.ID,
		Status:         charge.Status,
		FailureCode:    charge.FailureCode,
		FailureMessage: charge.FailureMessage,
		AuthorizeURI:   charge.AuthorizeURI,
		Amount:         charge.Amount,
		Currency:       charge.Currency,
	}

	if charge.Card != nil {
		result.Card = &CardInfo{
			LastDigits:      charge.Card.LastDigits,
			Brand:           charge.Card.Brand,
			ExpirationMonth: charge.Card.ExpirationMonth,
			ExpirationYear:  charge.Card.ExpirationYear,
		}
	}

	return result, nil
}

func (s *ChargeService) ensureCustomerWithCard(ctx context.Context, token string) (string, error) {
	customerID := s.store.GetCustomerID()

	if customerID == "" {
		// First time: create customer with card attached
		log.Println("Creating new Omise customer...")
		cust, err := s.omise.CreateCustomer(ctx, omise.CreateCustomerParams{Card: token})
		if err != nil {
			return "", fmt.Errorf("create customer failed: %w", err)
		}
		customerID = cust.ID
		if err := s.store.SetCustomerID(customerID); err != nil {
			return "", fmt.Errorf("save customer ID failed: %w", err)
		}
		log.Printf("Customer created: %s", customerID)
	} else {
		// Customer exists: attach token so the charge can use it
		log.Printf("Attaching card to existing customer %s...", customerID)
		if _, err := s.omise.AttachCard(ctx, customerID, token); err != nil {
			return "", fmt.Errorf("attach card failed: %w", err)
		}
	}

	return customerID, nil
}
