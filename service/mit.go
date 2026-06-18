package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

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
	client *omise.Client
	store  *store.Store
}

func NewMITService(client *omise.Client, st *store.Store) *MITService {
	return &MITService{client: client, store: st}
}

// CreateMITCharge charges the specified (or default) card with standing_order recurring reason.
func (s *MITService) CreateMITCharge(ctx context.Context, amount string, cardID string) (*MITResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found — complete a CIT charge first")
	}

	firstChargeID := s.store.FirstCITChargeID()

	amountInt := parseInt64(amount)
	createCharge := &operations.CreateCharge{
		Customer:             customerID,
		Amount:               amountInt,
		Currency:             "THB",
		TransactionIndicator: omise.MIT,
		RecurringReason:      omise.StandingOrder,
		FirstCharge:          firstChargeID,
	}
	if cardID != "" {
		createCharge.Card = cardID
	}

	charge := &omise.Charge{}
	err := s.client.Do(charge, createCharge)
	if err != nil {
		// Retry without first_charge if it caused the error
		if firstChargeID != "" {
			log.Printf("MIT with first_charge failed, retrying without: %v", err)
			createCharge.FirstCharge = ""
			charge = &omise.Charge{}
			err = s.client.Do(charge, createCharge)
		}
		if err != nil {
			return nil, fmt.Errorf("create MIT charge failed: %w", err)
		}
	}

	s.store.AddCharge(store.Charge{
		ID:        charge.ID,
		Amount:    int(charge.Amount),
		Type:      "MIT",
		Status:    string(charge.Status),
		CreatedAt: time.Now(),
	})

	return &MITResult{
		ChargeID:       charge.ID,
		Status:         string(charge.Status),
		AuthorizeURI:   charge.AuthorizeURI,
		FailureCode:    ptrStr(charge.FailureCode),
		FailureMessage: ptrStr(charge.FailureMessage),
		Amount:         float64(charge.Amount),
		FirstCharge:    firstChargeID,
	}, nil
}
