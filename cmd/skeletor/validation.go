package main

import (
	"fmt"
	"strings"
)

// ValidateComplianceLevel checks if the provided compliance level is valid
func ValidateComplianceLevel(level string) error {
	validLevels := []string{"basic", "standard", "advanced"}
	for _, valid := range validLevels {
		if strings.ToLower(level) == valid {
			return nil
		}
	}
	return fmt.Errorf("invalid compliance level: %s (must be one of: %s)",
		level, strings.Join(validLevels, ", "))
}

// Note: ValidateMixinName function moved to security.go for comprehensive security validation

// TODO: Add validation functions for other inputs if needed (e.g., AuthorName, ModulePath)
