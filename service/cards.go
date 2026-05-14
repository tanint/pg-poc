package service

import (
	"context"
	"fmt"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

	"omise-poc/store"
)

// CardItem represents a card in the list.
type CardItem struct {
	ID              string `json:"id"`
	LastDigits      string `json:"last_digits"`
	Brand           string `json:"brand"`
	ExpirationMonth int    `json:"expiration_month"`
	ExpirationYear  int    `json:"expiration_year"`
	Name            string `json:"name"`
	IsDefault       bool   `json:"is_default"`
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
	client *omise.Client
	store  *store.Store
}

func NewCardService(client *omise.Client, st *store.Store) *CardService {
	return &CardService{client: client, store: st}
}

// ListCards fetches cards from Omise and merges default_card info.
func (s *CardService) ListCards(ctx context.Context) (*CardListResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found — complete a CIT charge first")
	}

	// Fetch customer to get default_card
	customer := &omise.Customer{}
	if err := s.client.Do(customer, &operations.RetrieveCustomer{CustomerID: customerID}); err != nil {
		return nil, fmt.Errorf("fetch customer failed: %w", err)
	}

	// Fetch cards
	cards := &omise.CardList{}
	if err := s.client.Do(cards, &operations.ListCards{CustomerID: customerID}); err != nil {
		return nil, fmt.Errorf("fetch cards failed: %w", err)
	}

	items := make([]CardItem, 0, len(cards.Data))
	for _, card := range cards.Data {
		items = append(items, CardItem{
			ID:              card.ID,
			LastDigits:      card.LastDigits,
			Brand:           card.Brand,
			ExpirationMonth: int(card.ExpirationMonth),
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

	customer := &omise.Customer{}
	if err := s.client.Do(customer, &operations.UpdateCustomer{
		CustomerID: customerID,
		Card:       token,
	}); err != nil {
		return "", fmt.Errorf("attach card failed: %w", err)
	}

	return customer.DefaultCard, nil
}

// DeleteCard removes a card and returns the new default card.
func (s *CardService) DeleteCard(ctx context.Context, cardID string) (*CardDeleteResult, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return nil, fmt.Errorf("no customer found")
	}

	del := &omise.Deletion{}
	if err := s.client.Do(del, &operations.DestroyCard{
		CustomerID: customerID,
		CardID:     cardID,
	}); err != nil {
		return nil, fmt.Errorf("delete card failed: %w", err)
	}

	// Check new default after deletion
	customer := &omise.Customer{}
	s.client.Do(customer, &operations.RetrieveCustomer{CustomerID: customerID})

	return &CardDeleteResult{
		Deleted:        del.Deleted,
		ID:             del.ID,
		NewDefaultCard: customer.DefaultCard,
	}, nil
}

// SetDefaultCard sets a card as the customer's default.
func (s *CardService) SetDefaultCard(ctx context.Context, cardID string) (string, error) {
	customerID := s.store.GetCustomerID()
	if customerID == "" {
		return "", fmt.Errorf("no customer found")
	}

	customer := &omise.Customer{}
	if err := s.client.Do(customer, &operations.UpdateCustomer{
		CustomerID:  customerID,
		DefaultCard: cardID,
	}); err != nil {
		return "", fmt.Errorf("set default card failed: %w", err)
	}

	return customer.DefaultCard, nil
}
