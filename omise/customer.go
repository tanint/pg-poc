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

// CreateCustomerParams holds parameters for creating a customer.
type CreateCustomerParams struct {
	Email       string
	Description string
	Card        string // Token ID to attach
}

// CreateCustomer creates a new customer.
func (c *Client) CreateCustomer(ctx context.Context, p CreateCustomerParams) (*Customer, error) {
	params := url.Values{}
	if p.Card != "" {
		params.Set("card", p.Card)
	}
	if p.Email != "" {
		params.Set("email", p.Email)
	}
	if p.Description != "" {
		params.Set("description", p.Description)
	}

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
