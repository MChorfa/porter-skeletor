package pkg

import (
	"fmt"
	"os"
	"os/exec"
)

// ErrorSeverity defines the severity level of errors
type ErrorSeverity int

const (
	// ErrorSeverityInfo - informational, don't fail build
	ErrorSeverityInfo ErrorSeverity = iota
	// ErrorSeverityWarning - warning, log but don't fail build
	ErrorSeverityWarning
	// ErrorSeverityError - error, fail build but continue other steps
	ErrorSeverityError
	// ErrorSeverityCritical - critical error, fail build immediately
	ErrorSeverityCritical
)

// BuildError represents a structured build error
type BuildError struct {
	Command   string
	Severity  ErrorSeverity
	Message   string
	Err       error
	ExitCode  int
}

func (be *BuildError) Error() string {
	return fmt.Sprintf("%s failed: %s (exit code: %d)", be.Command, be.Message, be.ExitCode)
}

// ErrorHandler manages error reporting and failure decisions
type ErrorHandler struct {
	errors   []BuildError
	warnings []BuildError
}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{
		errors:   make([]BuildError, 0),
		warnings: make([]BuildError, 0),
	}
}

// HandleCommandError processes command execution errors based on severity
func (eh *ErrorHandler) HandleCommandError(cmd *exec.Cmd, err error, severity ErrorSeverity, context string) error {
	if err == nil {
		fmt.Printf("  - %s: OK\n", context)
		return nil
	}

	// Extract exit code
	exitCode := -1
	if exitError, ok := err.(*exec.ExitError); ok {
		exitCode = exitError.ExitCode()
	}

	buildErr := BuildError{
		Command:  cmd.String(),
		Severity: severity,
		Message:  context,
		Err:      err,
		ExitCode: exitCode,
	}

	switch severity {
	case ErrorSeverityInfo:
		fmt.Printf("  ℹ %s: %s\n", context, err.Error())
		return nil

	case ErrorSeverityWarning:
		fmt.Printf("  ⚠ Warning: %s failed: %s\n", context, err.Error())
		eh.warnings = append(eh.warnings, buildErr)
		return nil

	case ErrorSeverityError:
		fmt.Printf("  ❌ Error: %s failed: %s\n", context, err.Error())
		eh.errors = append(eh.errors, buildErr)
		return &buildErr

	case ErrorSeverityCritical:
		fmt.Printf("  🚨 Critical: %s failed: %s\n", context, err.Error())
		eh.errors = append(eh.errors, buildErr)
		return &buildErr

	default:
		fmt.Printf("  ❓ Unknown severity: %s failed: %s\n", context, err.Error())
		return &buildErr
	}
}

// ShouldFailBuild determines if build should fail based on accumulated errors
func (eh *ErrorHandler) ShouldFailBuild() bool {
	return len(eh.errors) > 0
}

// PrintSummary prints a summary of all errors and warnings
func (eh *ErrorHandler) PrintSummary() {
	if len(eh.warnings) > 0 {
		fmt.Printf("\n⚠ Warnings (%d):\n", len(eh.warnings))
		for _, warning := range eh.warnings {
			fmt.Printf("  - %s\n", warning.Message)
		}
	}

	if len(eh.errors) > 0 {
		fmt.Printf("\n❌ Errors (%d):\n", len(eh.errors))
		for _, err := range eh.errors {
			fmt.Printf("  - %s\n", err.Message)
		}
	}

	if len(eh.errors) == 0 && len(eh.warnings) == 0 {
		fmt.Println("\n✅ All checks passed successfully!")
	}
}

// FailIfErrors exits with error code 1 if there are any errors
func (eh *ErrorHandler) FailIfErrors() {
	if eh.ShouldFailBuild() {
		eh.PrintSummary()
		fmt.Printf("\nBuild failed due to %d error(s)\n", len(eh.errors))
		os.Exit(1)
	}
}