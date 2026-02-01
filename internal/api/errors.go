package api

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError represents an error returned by the API.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// apiErrorResponse represents the JSON error format from the API.
type apiErrorResponse struct {
	Error string `json:"error"`
}

func (e *APIError) Error() string {
	// Try to parse the message as JSON to extract the actual error
	msg := strings.TrimSpace(e.Message)
	var errResp apiErrorResponse
	if err := json.Unmarshal([]byte(msg), &errResp); err == nil && errResp.Error != "" {
		return fmt.Sprintf("API error %d: %s", e.Code, errResp.Error)
	}
	return fmt.Sprintf("API error %d: %s", e.Code, msg)
}
