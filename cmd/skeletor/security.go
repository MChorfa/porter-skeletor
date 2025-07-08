package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	
	"github.com/getporter/skeletor/pkg"
)

// ValidateTemplateURL validates and sanitizes template URLs to prevent injection attacks
func ValidateTemplateURL(templateURL string) error {
	if templateURL == "" {
		return nil // Empty URL is valid (will use embedded templates)
	}
	
	// Check URL length to prevent buffer overflow attacks
	if len(templateURL) > pkg.MaxURLLength {
		return fmt.Errorf("template URL too long (max %d characters)", pkg.MaxURLLength)
	}
	
	// Parse the URL to validate structure
	parsedURL, err := url.Parse(templateURL)
	if err != nil {
		return fmt.Errorf("invalid template URL format: %w", err)
	}
	
	// Only allow specific schemes for security
	allowedSchemes := map[string]bool{
		pkg.AllowedSchemesHTTPS: true,
		pkg.AllowedSchemesGit:   true,
		pkg.AllowedSchemesSSH:   true,
	}
	
	if !allowedSchemes[parsedURL.Scheme] {
		return fmt.Errorf(pkg.ErrUnsupportedScheme, parsedURL.Scheme)
	}
	
	// Validate hostname for git URLs
	if parsedURL.Host == "" {
		return fmt.Errorf("template URL must have a valid hostname")
	}
	
	// Check for suspicious patterns that could indicate injection attempts
	for _, pattern := range pkg.SuspiciousPatterns {
		if strings.Contains(templateURL, pattern) {
			return fmt.Errorf("template URL contains suspicious characters: %s", pattern)
		}
	}
	
	return nil
}

// ValidateTemplatePath validates local template directory paths
func ValidateTemplatePath(templateDir string) error {
	if templateDir == "" {
		return nil // Empty path is valid (will use embedded templates)
	}
	
	// Check path length
	if len(templateDir) > pkg.MaxPathLength {
		return fmt.Errorf("template path too long (max %d characters)", pkg.MaxPathLength)
	}
	
	// Clean and validate the path
	cleanPath := filepath.Clean(templateDir)
	
	// Prevent path traversal attacks
	if strings.Contains(cleanPath, "..") {
		return fmt.Errorf(pkg.ErrPathTraversal)
	}
	
	// Ensure the path is absolute or relative without dangerous patterns
	if strings.HasPrefix(cleanPath, "/") {
		// Absolute path - ensure it's not accessing system directories
		for _, sysDir := range pkg.SystemDirectories {
			if strings.HasPrefix(cleanPath, sysDir) {
				return fmt.Errorf("template path cannot access system directory: %s", sysDir)
			}
		}
	}
	
	// Check if the path exists and is a directory
	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("template directory does not exist: %s", cleanPath)
		}
		return fmt.Errorf("failed to access template directory %s: %w", cleanPath, err)
	}
	
	if !fileInfo.IsDir() {
		return fmt.Errorf("template path is not a directory: %s", cleanPath)
	}
	
	return nil
}

// ValidateOutputPath validates and sanitizes output directory paths
func ValidateOutputPath(outputDir string) error {
	if outputDir == "" {
		return nil // Empty is valid, will be defaulted
	}
	
	// Check path length
	if len(outputDir) > pkg.MaxPathLength {
		return fmt.Errorf("output path too long (max %d characters)", pkg.MaxPathLength)
	}
	
	// Clean the path
	cleanPath := filepath.Clean(outputDir)
	
	// Prevent path traversal attacks
	if strings.Contains(cleanPath, "..") {
		return fmt.Errorf(pkg.ErrPathTraversal)
	}
	
	// If absolute path, ensure it's not accessing system directories
	if filepath.IsAbs(cleanPath) {
		for _, sysDir := range pkg.SystemDirectories {
			if strings.HasPrefix(cleanPath, sysDir) {
				return fmt.Errorf("output path cannot access system directory: %s", sysDir)
			}
		}
	}
	
	return nil
}

// ValidateMixinName validates mixin names for security and convention
func ValidateMixinName(name string) error {
	if name == "" {
		return fmt.Errorf("mixin name cannot be empty")
	}
	
	// Check length
	if len(name) > pkg.MaxMixinNameLength {
		return fmt.Errorf(pkg.ErrMixinNameTooLong, pkg.MaxMixinNameLength)
	}
	
	// Validate format - only lowercase letters, numbers, and hyphens
	validNameRegex := regexp.MustCompile(`^[a-z0-9-]+$`)
	if !validNameRegex.MatchString(name) {
		return fmt.Errorf(pkg.ErrInvalidMixinName)
	}
	
	// Prevent names that start or end with hyphens
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return fmt.Errorf("mixin name cannot start or end with hyphens")
	}
	
	// Prevent consecutive hyphens
	if strings.Contains(name, "--") {
		return fmt.Errorf("mixin name cannot contain consecutive hyphens")
	}
	
	// Prevent reserved names
	for _, reserved := range pkg.ReservedMixinNames {
		if strings.EqualFold(name, reserved) {
			return fmt.Errorf("mixin name '%s' is reserved", name)
		}
	}
	
	return nil
}

// ValidateModulePath validates Go module paths
func ValidateModulePath(modulePath string) error {
	if modulePath == "" {
		return nil // Will be defaulted
	}
	
	// Check length
	if len(modulePath) > pkg.MaxModulePathLength {
		return fmt.Errorf("module path too long (max %d characters)", pkg.MaxModulePathLength)
	}
	
	// Basic format validation for Go module paths
	// Should be like github.com/user/repo or domain.com/path
	moduleRegex := regexp.MustCompile(`^[a-zA-Z0-9.-]+(/[a-zA-Z0-9._-]+)*$`)
	if !moduleRegex.MatchString(modulePath) {
		return fmt.Errorf("invalid Go module path format")
	}
	
	// Should contain at least one slash (domain/path)
	if !strings.Contains(modulePath, "/") {
		return fmt.Errorf("module path must contain a domain and path (e.g., github.com/user/repo)")
	}
	
	return nil
}

// ValidateAuthorName validates author names
func ValidateAuthorName(authorName string) error {
	if authorName == "" {
		return fmt.Errorf("author name cannot be empty")
	}
	
	// Check length
	if len(authorName) > pkg.MaxAuthorNameLength {
		return fmt.Errorf("author name too long (max %d characters)", pkg.MaxAuthorNameLength)
	}
	
	// Prevent control characters and dangerous patterns
	for _, char := range authorName {
		if char < 32 || char == 127 { // Control characters
			return fmt.Errorf("author name contains invalid control characters")
		}
	}
	
	// Prevent script injection patterns
	lowerName := strings.ToLower(authorName)
	for _, pattern := range pkg.DangerousScriptPatterns {
		if strings.Contains(lowerName, pattern) {
			return fmt.Errorf("author name contains suspicious patterns")
		}
	}
	
	return nil
}

// createCommand creates a command with proper argument handling to prevent injection
func createCommand(name string, args ...string) *exec.Cmd {
	// Use exec.Command which properly separates command and arguments
	// This prevents shell injection as arguments are passed separately
	return exec.Command(name, args...)
}