package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"omise-poc/omise"
	"omise-poc/store"
)

// MITResult holds the result of an MIT charge.
type MITResult struct {
	ChargeID       string
	Status         string
	AuthorizeURI   string
	FailureCode    string
	FailureMessage string
	Amount         float64
	FirstCharge    string
}

// MITService handles MIT charge business logic.
type MITService struct {
	omise *omise.Client
	store *store.Store
}

func NewMITService(client *omise.Client, st *store.Store) *MITService {
	return &MITService{omise: client, store: st}
}

// CreateMITCharge charges the default card with standing_order recurring reason.
func (s *MITService) CreateMITCharge(ctx context.Context, amount string) (*MITResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found — complete a CIT charge first")
	}

	firstChargeID := s.store.FirstCITChargeID()

	log.Printf("Creating MIT charge: amount=%s, customer=%s, first_charge=%s", amount, customerID, firstChargeID)

	charge, err := s.omise.CreateCharge(ctx, omise.ChargeParams{
		Customer:             customerID,
		Amount:               amount,
		Currency:             "THB",
		Capture:              true,
		TransactionIndicator: "MIT",
		RecurringReason:      "standing_order",
		FirstCharge:          firstChargeID,
	})
	if err != nil {
		// If first_charge caused the error, retry without it
		if firstChargeID != "" {
			log.Printf("MIT with first_charge failed, retrying without: %v", err)
			charge, err = s.omise.CreateCharge(ctx, omise.ChargeParams{
				Customer:             customerID,
				Amount:               amount,
				Currency:             "THB",
				Capture:              true,
				TransactionIndicator: "MIT",
				RecurringReason:      "standing_order",
			})
		}
		if err != nil {
			return nil, fmt.Errorf("create MIT charge failed: %w", err)
		}
	}

	s.store.AddCharge(store.Charge{
		ID:          charge.ID,
		Amount:      int(charge.Amount),
		Type:        "MIT",
		Status:      charge.Status,
		CreatedAt:   time.Now(),
		RawResponse: charge.Raw,
	})

	log.Printf("MIT charge created: %s (status=%s)", charge.ID, charge.Status)

	return &MITResult{
		ChargeID:       charge.ID,
		Status:         charge.Status,
		AuthorizeURI:   charge.AuthorizeURI,
		FailureCode:    charge.FailureCode,
		FailureMessage: charge.FailureMessage,
		Amount:         charge.Amount,
		FirstCharge:    firstChargeID,
	}, nil
}
