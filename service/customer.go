package service

import (
	"context"
	"fmt"

	"github.com/omise/omise-go"
	"github.com/omise/omise-go/operations"

	"omise-poc/store"
)

// CustomerInfo represents customer details for display/edit.
type CustomerInfo struct {
	ID          string         `json:"id"`
	Email       string         `json:"email"`
	Description string         `json:"description"`
	DefaultCard string         `json:"default_card"`
	CreatedAt   string         `json:"created_at"`
	Metadata    map[string]any `json:"metadata"`
	Cards       []CardItem     `json:"cards"`
}

// CustomerListItem is a summary for the customer list.
type CustomerListItem struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

// CustomerService handles customer management business logic.
type CustomerService struct {
	client *omise.Client
	store  *store.Store
}

func NewCustomerService(client *omise.Client, st *store.Store) *CustomerService {
	return &CustomerService{client: client, store: st}
}

// ListCustomers fetches all customers from Omise.
func (s *CustomerService) ListCustomers(ctx context.Context) ([]CustomerListItem, error) {
	customers := &omise.CustomerList{}
	if err := s.client.Do(customers, &operations.ListCustomers{}); err != nil {
		return nil, fmt.Errorf("list customers failed: %w", err)
	}

	items := make([]CustomerListItem, 0, len(customers.Data))
	for _, c := range customers.Data {
		items = append(items, CustomerListItem{
			ID:          c.ID,
			Email:       c.Email,
			Description: c.Description,
			CreatedAt:   c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return items, nil
}

// GetCustomer fetches a single customer by ID.
func (s *CustomerService) GetCustomer(ctx context.Context, customerID string) (*CustomerInfo, error) {
	customer := &omise.Customer{}
	if err := s.client.Do(customer, &operations.RetrieveCustomer{CustomerID: customerID}); err != nil {
		return nil, fmt.Errorf("retrieve customer failed: %w", err)
	}

	// Fetch cards for this customer
	cards := &omise.CardList{}
	s.client.Do(cards, &operations.ListCards{CustomerID: customerID})

	cardItems := make([]CardItem, 0, len(cards.Data))
	for _, card := range cards.Data {
		cardItems = append(cardItems, CardItem{
			ID:              card.ID,
			LastDigits:      card.LastDigits,
			Brand:           card.Brand,
			ExpirationMonth: int(card.ExpirationMonth),
			ExpirationYear:  card.ExpirationYear,
			Name:            card.Name,
			IsDefault:       card.ID == customer.DefaultCard,
		})
	}

	metadata := make(map[string]any)
	if customer.Metadata != nil {
		for k, v := range customer.Metadata {
			metadata[k] = v
		}
	}

	return &CustomerInfo{
		ID:          customer.ID,
		Email:       customer.Email,
		Description: customer.Description,
		DefaultCard: customer.DefaultCard,
		CreatedAt:   customer.CreatedAt.Format("2006-01-02 15:04:05"),
		Metadata:    metadata,
		Cards:       cardItems,
	}, nil
}

// UpdateCustomer updates a customer's email, description, and metadata.
func (s *CustomerService) UpdateCustomer(ctx context.Context, customerID, email, description string, metadata map[string]interface{}) (*CustomerInfo, error) {
	updateOp := &operations.UpdateCustomer{
		CustomerID:  customerID,
		Email:       email,
		Description: description,
		Metadata:    metadata,
	}

	customer := &omise.Customer{}
	if err := s.client.Do(customer, updateOp); err != nil {
		return nil, fmt.Errorf("update customer failed: %w", err)
	}

	meta := make(map[string]any)
	if customer.Metadata != nil {
		for k, v := range customer.Metadata {
			meta[k] = v
		}
	}

	return &CustomerInfo{
		ID:          customer.ID,
		Email:       customer.Email,
		Description: customer.Description,
		DefaultCard: customer.DefaultCard,
		CreatedAt:   customer.CreatedAt.Format("2006-01-02 15:04:05"),
		Metadata:    meta,
	}, nil
}
