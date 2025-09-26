package utils

import (
	"fmt"
	"time"
)

// GenerateID generates a unique ID string.
func GenerateID() string {
	// Example: return a simple timestamp-based ID
	return fmt.Sprintf("id-%d", time.Now().UnixNano())
}
