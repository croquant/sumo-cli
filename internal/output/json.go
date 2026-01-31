package output

import (
	"encoding/json"
	"fmt"
	"os"
)

// Response represents the standard JSON response format.
type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Print outputs a successful response with the given data.
func Print(data any) {
	resp := Response{
		Success: true,
		Data:    data,
	}
	output, _ := json.Marshal(resp)
	fmt.Println(string(output))
}

// PrintPretty outputs a successful response with indented formatting.
func PrintPretty(data any) {
	resp := Response{
		Success: true,
		Data:    data,
	}
	output, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println(string(output))
}

// PrintError outputs an error response.
func PrintError(err error) {
	resp := Response{
		Success: false,
		Error:   err.Error(),
	}
	output, _ := json.Marshal(resp)
	fmt.Fprintln(os.Stderr, string(output))
}

// PrintErrorPretty outputs an error response with indented formatting.
func PrintErrorPretty(err error) {
	resp := Response{
		Success: false,
		Error:   err.Error(),
	}
	output, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintln(os.Stderr, string(output))
}
