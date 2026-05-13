package omise

import "context"

// Card represents an Omise card.
type Card struct {
	ID              string  `json:"id"`
	LastDigits      string  `json:"last_digits"`
	Brand           string  `json:"brand"`
	ExpirationMonth float64 `json:"expiration_month"`
	ExpirationYear  float64 `json:"expiration_year"`
	Name            string  `json:"name"`
}

// CardList represents a paginated list of cards.
type CardList struct {
	Data   []Card `json:"data"`
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

// CardDeleteResponse represents the response from deleting a card.
type CardDeleteResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// ListCards fetches all cards for a customer.
func (c *Client) ListCards(ctx context.Context, customerID string) (*CardList, error) {
	var list CardList
	if err := c.api(ctx, "GET", "/customers/"+customerID+"/cards", nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// DeleteCard removes a card from a customer.
func (c *Client) DeleteCard(ctx context.Context, customerID, cardID string) (*CardDeleteResponse, error) {
	var resp CardDeleteResponse
	if err := c.api(ctx, "DELETE", "/customers/"+customerID+"/cards/"+cardID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
