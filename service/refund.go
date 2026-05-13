package service

import (
	"context"
	"fmt"
	"log"

	"omise-poc/omise"
	"omise-poc/store"
)

// RefundResult holds the result of a refund operation.
type RefundResult struct {
	Refund *RefundInfo
	Charge *ChargeAfterRefund
}

// RefundInfo holds refund details.
type RefundInfo struct {
	ID       string
	Amount   float64
	Status   string
	Voided   bool
	Currency string
}

// ChargeAfterRefund holds charge state after refund.
type ChargeAfterRefund struct {
	ID             string
	Amount         float64
	RefundedAmount float64
	Refundable     bool
	Status         string
}

// RefundService handles refund business logic.
type RefundService struct {
	omise *omise.Client
	store *store.Store
}

func NewRefundService(client *omise.Client, st *store.Store) *RefundService {
	return &RefundService{omise: client, store: st}
}

// CreateRefund creates a full or partial refund. Empty amount = full refund.
func (s *RefundService) CreateRefund(ctx context.Context, chargeID, amount string) (*RefundResult, error) {
	log.Printf("Creating refund: charge=%s, amount=%s (empty=full)", chargeID, amount)

	refund, err := s.omise.CreateRefund(ctx, chargeID, amount)
	if err != nil {
		return nil, fmt.Errorf("create refund failed: %w", err)
	}

	log.Printf("Refund created: %s (status=%s, voided=%v)", refund.ID, refund.Status, refund.Voided)

	result := &RefundResult{
		Refund: &RefundInfo{
			ID:       refund.ID,
			Amount:   refund.Amount,
			Status:   refund.Status,
			Voided:   refund.Voided,
			Currency: refund.Currency,
		},
	}

	// Fetch updated charge state
	charge, err := s.omise.GetCharge(ctx, chargeID)
	if err != nil {
		log.Printf("Warning: could not fetch charge after refund: %v", err)
	} else {
		result.Charge = &ChargeAfterRefund{
			ID:             charge.ID,
			Amount:         charge.Amount,
			RefundedAmount: charge.RefundedAmount,
			Refundable:     charge.Refundable,
			Status:         charge.Status,
		}
	}

	return result, nil
}

// GetCharges returns all charges from state.
func (s *RefundService) GetCharges() []store.Charge {
	return s.store.GetCharges()
}
