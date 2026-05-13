package service

import (
	"context"
	"fmt"
	"log"

	"omise-poc/omise"
	"omise-poc/store"
)

// CardItem represents a card in the list.
type CardItem struct {
	ID              string  `json:"id"`
	LastDigits      string  `json:"last_digits"`
	Brand           string  `json:"brand"`
	ExpirationMonth float64 `json:"expiration_month"`
	ExpirationYear  float64 `json:"expiration_year"`
	Name            string  `json:"name"`
	IsDefault       bool    `json:"is_default"`
}

// CardListResult holds the card list response.
type CardListResult struct {
	Cards       []CardItem `json:"cards"`
	DefaultCard string     `json:"default_card"`
	CustomerID  string     `json:"customer_id"`
}

// CardDeleteResult holds the result of a card deletion.
type CardDeleteResult struct {
	Deleted        bool   `json:"deleted"`
	ID             string `json:"id"`
	NewDefaultCard string `json:"new_default_card"`
}

// CardService handles card management business logic.
type CardService struct {
	omise *omise.Client
	store *store.Store
}

func NewCardService(client *omise.Client, st *store.Store) *CardService {
	return &CardService{omise: client, store: st}
}

// ListCards fetches cards from Omise and merges default_card info.
func (s *CardService) ListCards(ctx context.Context) (*CardListResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found — complete a CIT charge first")
	}

	customer, err := s.omise.GetCustomer(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("fetch customer failed: %w", err)
	}

	cardList, err := s.omise.ListCards(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("fetch cards failed: %w", err)
	}

	items := make([]CardItem, 0, len(cardList.Data))
	for _, card := range cardList.Data {
		items = append(items, CardItem{
			ID:              card.ID,
			LastDigits:      card.LastDigits,
			Brand:           card.Brand,
			ExpirationMonth: card.ExpirationMonth,
			ExpirationYear:  card.ExpirationYear,
			Name:            card.Name,
			IsDefault:       card.ID == customer.DefaultCard,
		})
	}

	return &CardListResult{
		Cards:       items,
		DefaultCard: customer.DefaultCard,
		CustomerID:  customerID,
	}, nil
}

// AddCard attaches a new card token to the existing customer.
func (s *CardService) AddCard(ctx context.Context, token string) (string, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return "", fmt.Errorf("no customer found — complete a CIT charge first")
	}

	log.Printf("Attaching new card to customer %s...", customerID)

	customer, err := s.omise.AttachCard(ctx, customerID, token)
	if err != nil {
		return "", fmt.Errorf("attach card failed: %w", err)
	}

	log.Printf("Card attached. Default card: %s", customer.DefaultCard)
	return customer.DefaultCard, nil
}

// DeleteCard removes a card and returns the new default card.
func (s *CardService) DeleteCard(ctx context.Context, cardID string) (*CardDeleteResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found")
	}

	log.Printf("Deleting card %s from customer %s...", cardID, customerID)

	resp, err := s.omise.DeleteCard(ctx, customerID, cardID)
	if err != nil {
		return nil, fmt.Errorf("delete card failed: %w", err)
	}

	// Check new default after deletion
	customer, _ := s.omise.GetCustomer(ctx, customerID)
	newDefault := ""
	if customer != nil {
		newDefault = customer.DefaultCard
	}

	log.Printf("Card deleted. New default card: %s", newDefault)

	return &CardDeleteResult{
		Deleted:        resp.Deleted,
		ID:             resp.ID,
		NewDefaultCard: newDefault,
	}, nil
}

// SetDefaultCard sets a card as the customer's default.
func (s *CardService) SetDefaultCard(ctx context.Context, cardID string) (string, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return "", fmt.Errorf("no customer found")
	}

	log.Printf("Setting default card to %s for customer %s...", cardID, customerID)

	customer, err := s.omise.SetDefaultCard(ctx, customerID, cardID)
	if err != nil {
		return "", fmt.Errorf("set default card failed: %w", err)
	}

	log.Printf("Default card set to: %s", customer.DefaultCard)
	return customer.DefaultCard, nil
}
