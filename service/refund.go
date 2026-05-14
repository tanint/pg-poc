package service

import (
	"context"
	"fmt"
	"log"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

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
	client *omise.Client
	store  *store.Store
}

func NewRefundService(client *omise.Client, st *store.Store) *RefundService {
	return &RefundService{client: client, store: st}
}

// CreateRefund creates a full or partial refund. Empty amount = full refund.
func (s *RefundService) CreateRefund(ctx context.Context, chargeID, amount string) (*RefundResult, error) {
	createRefund := &operations.CreateRefund{
		ChargeID: chargeID,
	}
	if amount != "" {
		createRefund.Amount = parseInt64(amount)
	}

	refund := &omise.Refund{}
	if err := s.client.Do(refund, createRefund); err != nil {
		return nil, fmt.Errorf("create refund failed: %w", err)
	}

	result := &RefundResult{
		Refund: &RefundInfo{
			ID:       refund.ID,
			Amount:   float64(refund.Amount),
			Status:   string(refund.Status),
			Voided:   refund.Voided,
			Currency: string(refund.Currency),
		},
	}

	// Fetch updated charge state
	charge := &omise.Charge{}
	if err := s.client.Do(charge, &operations.RetrieveCharge{ChargeID: chargeID}); err != nil {
		log.Printf("Warning: could not fetch charge after refund: %v", err)
	} else {
		refundable := charge.RefundedAmount < charge.Amount
		result.Charge = &ChargeAfterRefund{
			ID:             charge.ID,
			Amount:         float64(charge.Amount),
			RefundedAmount: float64(charge.RefundedAmount),
			Refundable:     refundable,
			Status:         string(charge.Status),
		}
	}

	return result, nil
}

// GetCharges returns all charges from state.
func (s *RefundService) GetCharges() []store.Charge {
	return s.store.GetCharges()
}
