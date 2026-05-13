package omise

import (
	"context"
	"net/url"
)

// Customer represents an Omise customer.
type Customer struct {
	ID          string `json:"id"`
	DefaultCard string `json:"default_card"`
	Email       string `json:"email"`
	Description string `json:"description"`
}

// CreateCustomer creates a new customer with a card token attached.
func (c *Client) CreateCustomer(ctx context.Context, cardToken string) (*Customer, error) {
	params := url.Values{"card": {cardToken}}
	var cust Customer
	if err := c.api(ctx, "POST", "/customers", params, &cust); err != nil {
		return nil, err
	}
	return &cust, nil
}

// GetCustomer fetches a customer by ID.
func (c *Client) GetCustomer(ctx context.Context, customerID string) (*Customer, error) {
	var cust Customer
	if err := c.api(ctx, "GET", "/customers/"+customerID, nil, &cust); err != nil {
		return nil, err
	}
	return &cust, nil
}

// AttachCard attaches a card token to an existing customer.
func (c *Client) AttachCard(ctx context.Context, customerID, cardToken string) (*Customer, error) {
	params := url.Values{"card": {cardToken}}
	var cust Customer
	if err := c.api(ctx, "PATCH", "/customers/"+customerID, params, &cust); err != nil {
		return nil, err
	}
	return &cust, nil
}

// SetDefaultCard sets the default card for a customer.
func (c *Client) SetDefaultCard(ctx context.Context, customerID, cardID string) (*Customer, error) {
	params := url.Values{"default_card": {cardID}}
	var cust Customer
	if err := c.api(ctx, "PATCH", "/customers/"+customerID, params, &cust); err != nil {
		return nil, err
	}
	return &cust, nil
}
