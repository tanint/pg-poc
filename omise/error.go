package omise

import "fmt"

// Error represents an Omise API error response.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("omise: %s - %s", e.Code, e.Message)
}
