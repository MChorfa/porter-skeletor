package pkg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ValidationSuite represents a collection of validation commands
type ValidationSuite struct {
	commands []ValidationCommand
	eh       *ErrorHandler
}

// ValidationCommand represents a single validation command
type ValidationCommand struct {
	Name        string
	Args        []string
	Severity    ErrorSeverity
	Description string
	WorkDir     string
}

// NewValidationSuite creates a new validation suite
func NewValidationSuite() *ValidationSuite {
	return &ValidationSuite{
		commands: make([]ValidationCommand, 0),
		eh:       NewErrorHandler(),
	}
}

// AddCommand adds a validation command to the suite
func (vs *ValidationSuite) AddCommand(name string, args []string, severity ErrorSeverity, description string) *ValidationSuite {
	vs.commands = append(vs.commands, ValidationCommand{
		Name:        name,
		Args:        args,
		Severity:    severity,
		Description: description,
	})
	return vs
}

// AddCommandWithWorkDir adds a validation command with a specific working directory
func (vs *ValidationSuite) AddCommandWithWorkDir(name string, args []string, severity ErrorSeverity, description, workDir string) *ValidationSuite {
	vs.commands = append(vs.commands, ValidationCommand{
		Name:        name,
		Args:        args,
		Severity:    severity,
		Description: description,
		WorkDir:     workDir,
	})
	return vs
}

// Run executes all validation commands in the suite
func (vs *ValidationSuite) Run() error {
	for _, cmd := range vs.commands {
		if err := vs.runSingleCommand(cmd); err != nil && cmd.Severity == ErrorSeverityCritical {
			return err // Stop immediately on critical errors
		}
	}

	vs.eh.PrintSummary()
	return nil
}

// RunAndFailOnError executes all commands and fails if any errors occurred
func (vs *ValidationSuite) RunAndFailOnError() error {
	if err := vs.Run(); err != nil {
		return err
	}
	
	if vs.eh.ShouldFailBuild() {
		return fmt.Errorf("validation failed with %d errors", len(vs.eh.errors))
	}
	
	return nil
}

// runSingleCommand executes a single validation command
func (vs *ValidationSuite) runSingleCommand(cmd ValidationCommand) error {
	execCmd := exec.Command(cmd.Name, cmd.Args...)
	if cmd.WorkDir != "" {
		execCmd.Dir = cmd.WorkDir
	}
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr

	fmt.Printf("Running %s...\n", cmd.Description)
	err := execCmd.Run()
	return vs.eh.HandleCommandError(execCmd, err, cmd.Severity, cmd.Description)
}

// GetErrorCount returns the number of errors encountered
func (vs *ValidationSuite) GetErrorCount() int {
	return len(vs.eh.errors)
}

// GetWarningCount returns the number of warnings encountered
func (vs *ValidationSuite) GetWarningCount() int {
	return len(vs.eh.warnings)
}

// Standard validation suites for common scenarios

// CreateLintSuite creates a standard linting validation suite
func CreateLintSuite() *ValidationSuite {
	return NewValidationSuite().
		AddCommand("gosec", []string{"./..."}, ErrorSeverityWarning, "gosec security scan").
		AddCommand("govulncheck", []string{"./..."}, ErrorSeverityWarning, "govulncheck vulnerability scan").
		AddCommand("golangci-lint", []string{"run", "./..."}, ErrorSeverityError, "golangci-lint code quality")
}

// CreateBuildSuite creates a standard build validation suite
func CreateBuildSuite(workDir string) *ValidationSuite {
	suite := NewValidationSuite()
	if workDir != "" {
		return suite.
			AddCommandWithWorkDir("go", []string{"mod", "tidy"}, ErrorSeverityError, "go mod tidy", workDir).
			AddCommandWithWorkDir("go", []string{"build", "./..."}, ErrorSeverityError, "go build", workDir).
			AddCommandWithWorkDir("go", []string{"test", "./..."}, ErrorSeverityWarning, "go test", workDir)
	}
	
	return suite.
		AddCommand("go", []string{"mod", "tidy"}, ErrorSeverityError, "go mod tidy").
		AddCommand("go", []string{"build", "./..."}, ErrorSeverityError, "go build").
		AddCommand("go", []string{"test", "./..."}, ErrorSeverityError, "go test")
}

// CreatePostGenValidationSuite creates a validation suite for post-generation validation
func CreatePostGenValidationSuite(workDir string) *ValidationSuite {
	return NewValidationSuite().
		AddCommandWithWorkDir("go", []string{"mod", "tidy"}, ErrorSeverityError, "go mod tidy", workDir).
		AddCommandWithWorkDir("go", []string{"build", "./..."}, ErrorSeverityError, "go build", workDir).
		AddCommandWithWorkDir("go", []string{"test", "./..."}, ErrorSeverityWarning, "go test", workDir) // Tests as warnings for generated code
}

// FileExistenceValidator validates that required files exist
type FileExistenceValidator struct {
	workDir string
	eh      *ErrorHandler
}

// NewFileExistenceValidator creates a new file existence validator
func NewFileExistenceValidator(workDir string) *FileExistenceValidator {
	return &FileExistenceValidator{
		workDir: workDir,
		eh:      NewErrorHandler(),
	}
}

// ValidateFile checks if a file exists and reports appropriate error
func (fev *FileExistenceValidator) ValidateFile(filePath, description string, severity ErrorSeverity) error {
	fullPath := filepath.Join(fev.workDir, filePath)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		buildErr := BuildError{
			Command:  "file existence check",
			Severity: severity,
			Message:  fmt.Sprintf("%s missing: %s", description, filePath),
			Err:      err,
			ExitCode: 1,
		}
		
		switch severity {
		case ErrorSeverityWarning:
			fmt.Printf("  ⚠ Warning: %s\n", buildErr.Message)
			fev.eh.warnings = append(fev.eh.warnings, buildErr)
		case ErrorSeverityError, ErrorSeverityCritical:
			fmt.Printf("  ❌ Error: %s\n", buildErr.Message)
			fev.eh.errors = append(fev.eh.errors, buildErr)
			return &buildErr
		default:
			fmt.Printf("  ℹ Info: %s\n", buildErr.Message)
		}
	} else {
		fmt.Printf("  ✓ %s exists: %s\n", description, filePath)
	}
	
	return nil
}

// ValidateEnterpriseFeatureFiles validates enterprise feature files exist based on mixin type
func (fev *FileExistenceValidator) ValidateEnterpriseFeatureFiles(mixinType string) error {
	switch mixinType {
	case "enterprise-mixin", "security-mixin":
		// Security files for both enterprise and security mixins
		if err := fev.ValidateFile("pkg/security/security.go", "Security implementation", ErrorSeverityError); err != nil {
			return err
		}
		if err := fev.ValidateFile("configs/security.yaml", "Security configuration", ErrorSeverityError); err != nil {
			return err
		}
		
		// Additional files for full enterprise mixin
		if mixinType == "enterprise-mixin" {
			if err := fev.ValidateFile("pkg/compliance/compliance.go", "Compliance implementation", ErrorSeverityError); err != nil {
				return err
			}
			if err := fev.ValidateFile("pkg/auth/rbac.go", "Auth implementation", ErrorSeverityError); err != nil {
				return err
			}
			if err := fev.ValidateFile("pkg/observability/observability.go", "Observability implementation", ErrorSeverityError); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// PrintSummary prints the validation summary
func (fev *FileExistenceValidator) PrintSummary() {
	fev.eh.PrintSummary()
}

// GetErrorCount returns the number of errors
func (fev *FileExistenceValidator) GetErrorCount() int {
	return len(fev.eh.errors)
}

// Helper functions for common validation patterns

// ValidateGeneratedMixin validates a complete generated mixin
func ValidateGeneratedMixin(mixinPath, mixinName string) error {
	fmt.Printf("Validating generated mixin: %s\n", mixinName)
	
	// Build validation
	buildSuite := CreateBuildSuite(mixinPath)
	if err := buildSuite.Run(); err != nil {
		return fmt.Errorf("build validation failed: %w", err)
	}
	
	// Lint validation (warnings only)
	fmt.Println("Running lint validation...")
	lintSuite := CreateLintSuite()
	// Set working directory for all commands
	for i := range lintSuite.commands {
		lintSuite.commands[i].WorkDir = mixinPath
	}
	lintSuite.Run() // Don't fail on lint issues for generated code
	
	// Enterprise feature validation
	if strings.Contains(mixinName, "enterprise") || strings.Contains(mixinName, "security") {
		fmt.Println("Validating enterprise features...")
		fileValidator := NewFileExistenceValidator(mixinPath)
		if err := fileValidator.ValidateEnterpriseFeatureFiles(mixinName); err != nil {
			return fmt.Errorf("enterprise feature validation failed: %w", err)
		}
		fileValidator.PrintSummary()
	}
	
	// Only fail if build validation had errors
	if buildSuite.GetErrorCount() > 0 {
		return fmt.Errorf("mixin validation failed with %d build errors", buildSuite.GetErrorCount())
	}
	
	fmt.Printf("✅ Mixin %s validation completed successfully\n", mixinName)
	return nil
}