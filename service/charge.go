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
func (s *ChargeService) CreateCITCharge(ctx context.Context, token, amount string) (*ChargeResult, error) {
	customerID, err := s.ensureCustomerWithCard(ctx, token)
	if err != nil {
		return nil, err
	}

	log.Printf("Creating CIT charge: amount=%s, customer=%s", amount, customerID)

	charge, err := s.omise.CreateCharge(ctx, omise.ChargeParams{
		Customer:             customerID,
		Amount:               amount,
		Currency:             "THB",
		Capture:              true,
		ReturnURI:            s.cfg.BaseURL + "/result",
		TransactionIndicator: "CIT",
	})
	if err != nil {
		return nil, fmt.Errorf("create charge failed: %w", err)
	}

	s.store.AddCharge(store.Charge{
		ID:          charge.ID,
		Amount:      int(charge.Amount),
		Type:        "CIT",
		Status:      charge.Status,
		CreatedAt:   time.Now(),
		RawResponse: charge.Raw,
	})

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
		log.Println("Creating new Omise customer...")
		cust, err := s.omise.CreateCustomer(ctx, token)
		if err != nil {
			return "", fmt.Errorf("create customer failed: %w", err)
		}
		customerID = cust.ID
		if err := s.store.SetCustomerID(customerID); err != nil {
			return "", fmt.Errorf("save customer ID failed: %w", err)
		}
		log.Printf("Customer created: %s", customerID)
	} else {
		log.Printf("Attaching card to existing customer %s...", customerID)
		if _, err := s.omise.AttachCard(ctx, customerID, token); err != nil {
			return "", fmt.Errorf("attach card failed: %w", err)
		}
	}

	return customerID, nil
}
