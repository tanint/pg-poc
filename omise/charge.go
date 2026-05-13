package omise

import (
	"context"
	"net/url"
)

// Charge represents an Omise charge.
type Charge struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	AuthorizeURI   string  `json:"authorize_uri"`
	FailureCode    string  `json:"failure_code"`
	FailureMessage string  `json:"failure_message"`
	Card           *Card   `json:"card"`
	RefundedAmount float64 `json:"refunded_amount"`
	Refundable     bool    `json:"refundable"`
	Raw            any     `json:"-"` // Full raw response, not serialized by default
}

// ChargeParams holds parameters for creating a charge.
type ChargeParams struct {
	Customer             string
	Card                 string // Token ID (for CIT with new card)
	Amount               string
	Currency             string
	Capture              bool
	ReturnURI            string
	TransactionIndicator string // "CIT" or "MIT"
	RecurringReason      string // "standing_order" or "subscription"
	FirstCharge          string
}

// CreateCharge creates a new charge.
func (c *Client) CreateCharge(ctx context.Context, p ChargeParams) (*Charge, error) {
	params := url.Values{
		"amount":                {p.Amount},
		"currency":              {p.Currency},
		"capture":               {boolStr(p.Capture)},
		"transaction_indicator": {p.TransactionIndicator},
	}
	if p.Customer != "" {
		params.Set("customer", p.Customer)
	}
	if p.Card != "" {
		params.Set("card", p.Card)
	}
	if p.ReturnURI != "" {
		params.Set("return_uri", p.ReturnURI)
	}
	if p.RecurringReason != "" {
		params.Set("recurring_reason", p.RecurringReason)
	}
	if p.FirstCharge != "" {
		params.Set("first_charge", p.FirstCharge)
	}

	var charge Charge
	if err := c.apiWithRaw(ctx, "POST", "/charges", params, &charge); err != nil {
		return nil, err
	}
	return &charge, nil
}

// GetCharge fetches a charge by ID.
func (c *Client) GetCharge(ctx context.Context, chargeID string) (*Charge, error) {
	var charge Charge
	if err := c.apiWithRaw(ctx, "GET", "/charges/"+chargeID, nil, &charge); err != nil {
		return nil, err
	}
	return &charge, nil
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
