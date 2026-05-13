package omise

import "context"

// Account represents an Omise account.
type Account struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// GetAccount verifies API connectivity and returns account info.
func (c *Client) GetAccount(ctx context.Context) (*Account, error) {
	var acct Account
	if err := c.api(ctx, "GET", "/account", nil, &acct); err != nil {
		return nil, err
	}
	return &acct, nil
}
