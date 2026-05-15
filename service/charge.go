package service

import (
	"context"
	"fmt"
	"time"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

	"omise-poc/config"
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
	ExpirationMonth int
	ExpirationYear  int
}

// ChargeService handles CIT charge business logic.
type ChargeService struct {
	cfg    config.Config
	client *omise.Client
	store  *store.Store
}

func NewChargeService(cfg config.Config, client *omise.Client, st *store.Store) *ChargeService {
	return &ChargeService{cfg: cfg, client: client, store: st}
}

// ChargeWithToken creates a CIT charge using a new card token.
// Creates/reuses customer, attaches the card, then charges that specific card.
func (s *ChargeService) ChargeWithToken(ctx context.Context, token, amount string) (*ChargeResult, error) {
	customerID, cardID, err := s.ensureCustomerWithCard(token)
	if err != nil {
		return nil, err
	}

	return s.createCITCharge(customerID, cardID, amount)
}

// ChargeWithCard creates a CIT charge using an existing saved card.
func (s *ChargeService) ChargeWithCard(ctx context.Context, cardID, amount string) (*ChargeResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found — cannot charge saved card")
	}

	return s.createCITCharge(customerID, cardID, amount)
}

// GetChargeStatus fetches and returns the current status of a charge.
func (s *ChargeService) GetChargeStatus(ctx context.Context, chargeID string) (*ChargeStatusResult, error) {
	charge := &omise.Charge{}
	if err := s.client.Do(charge, &operations.RetrieveCharge{ChargeID: chargeID}); err != nil {
		return nil, fmt.Errorf("get charge failed: %w", err)
	}

	s.store.UpdateChargeStatus(chargeID, string(charge.Status))

	// Set first charge ID on first successful CIT
	if charge.Status == omise.ChargeSuccessful {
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
		Status:         string(charge.Status),
		FailureCode:    ptrStr(charge.FailureCode),
		FailureMessage: ptrStr(charge.FailureMessage),
		AuthorizeURI:   charge.AuthorizeURI,
		Amount:         float64(charge.Amount),
		Currency:       string(charge.Currency),
	}

	if charge.Card != nil {
		result.Card = &CardInfo{
			LastDigits:      charge.Card.LastDigits,
			Brand:           charge.Card.Brand,
			ExpirationMonth: int(charge.Card.ExpirationMonth),
			ExpirationYear:  charge.Card.ExpirationYear,
		}
	}

	return result, nil
}

// --- private ---

func (s *ChargeService) createCITCharge(customerID, cardID, amount string) (*ChargeResult, error) {
	createCharge := &operations.CreateCharge{
		Customer:             customerID,
		Amount:               parseInt64(amount),
		Currency:             "THB",
		ReturnURI:            s.cfg.BaseURL + "/result",
		TransactionIndicator: omise.CIT,
	}
	if cardID != "" {
		createCharge.Card = cardID
	}

	charge := &omise.Charge{}
	if err := s.client.Do(charge, createCharge); err != nil {
		return nil, fmt.Errorf("create charge failed: %w", err)
	}

	s.store.AddCharge(store.Charge{
		ID:        charge.ID,
		Amount:    int(charge.Amount),
		Type:      "CIT",
		Status:    string(charge.Status),
		CreatedAt: time.Now(),
	})

	return &ChargeResult{
		ChargeID:       charge.ID,
		Status:         string(charge.Status),
		AuthorizeURI:   charge.AuthorizeURI,
		FailureCode:    ptrStr(charge.FailureCode),
		FailureMessage: ptrStr(charge.FailureMessage),
	}, nil
}

func (s *ChargeService) ensureCustomerWithCard(token string) (string, string, error) {
	customerID := s.store.GetCustomerID()

	if customerID == "" {
		customer := &omise.Customer{}
		if err := s.client.Do(customer, &operations.CreateCustomer{Card: token}); err != nil {
			return "", "", fmt.Errorf("create customer failed: %w", err)
		}
		customerID = customer.ID
		if err := s.store.SetCustomerID(customerID); err != nil {
			return "", "", fmt.Errorf("save customer ID failed: %w", err)
		}
		// First card becomes default
		return customerID, customer.DefaultCard, nil
	}

	// Attach card to existing customer
	customer := &omise.Customer{}
	if err := s.client.Do(customer, &operations.UpdateCustomer{
		CustomerID: customerID,
		Card:       token,
	}); err != nil {
		return "", "", fmt.Errorf("attach card failed: %w", err)
	}

	// The newly attached card becomes the default
	return customerID, customer.DefaultCard, nil
}
