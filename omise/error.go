package omise

import "fmt"

// Error represents an Omise API error response.
type Error struct {
	StatusCode int    // HTTP status code
	Code       string // Omise error code (e.g., "not_found", "invalid_charge")
	Message    string // Human-readable error message
}

func (e *Error) Error() string {
	return fmt.Sprintf("omise: %s - %s", e.Code, e.Message)
}

// IsCode checks if the error matches a specific Omise error code.
func (e *Error) IsCode(code string) bool {
	return e.Code == code
}
