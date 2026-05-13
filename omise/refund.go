package omise

import (
	"context"
	"net/url"
)

// Refund represents an Omise refund.
type Refund struct {
	ID       string  `json:"id"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
	Voided   bool    `json:"voided"`
	Currency string  `json:"currency"`
}

// CreateRefund creates a refund on a charge.
// Empty amount refunds the full remaining amount.
func (c *Client) CreateRefund(ctx context.Context, chargeID, amount string) (*Refund, error) {
	var params url.Values
	if amount != "" {
		params = url.Values{"amount": {amount}}
	}

	var refund Refund
	if err := c.api(ctx, "POST", "/charges/"+chargeID+"/refunds", params, &refund); err != nil {
		return nil, err
	}
	return &refund, nil
}
