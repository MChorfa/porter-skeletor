package pkg

// Build and Version Configuration
const (
	// DefaultGoVersion is the Go version used in CI/CD and Docker builds
	DefaultGoVersion = "1.23"
	
	// DefaultGoImage is the base Docker image for Go builds
	DefaultGoImage = "golang:" + DefaultGoVersion + "-bookworm"
	
	// Tool versions (pinned for reproducible builds)
	GolangCILintVersion = "v1.61.0"
	GosecVersion        = "v2.21.4"
	GovulncheckVersion  = "v1.1.3"
	MageVersion         = "v1.15.0"
	GoreleaserVersion   = "v2.4.1"
	CosignVersion       = "v2.4.1"
	SyftVersion         = "v1.16.0"
)

// Template and Generation Constants
const (
	// DefaultTemplateRoot is the root directory for embedded templates
	DefaultTemplateRoot = "template"
	
	// TemplateFileExtension is the extension for template files
	TemplateFileExtension = ".tmpl"
	
	// TemplateConfigFile is the name of the template configuration file
	TemplateConfigFile = "template.json"
)

// Validation and Limits
const (
	// MaxURLLength is the maximum allowed length for template URLs
	MaxURLLength = 2048
	
	// MaxPathLength is the maximum allowed length for file paths
	MaxPathLength = 4096
	
	// MaxMixinNameLength is the maximum allowed length for mixin names
	MaxMixinNameLength = 100
	
	// MaxAuthorNameLength is the maximum allowed length for author names
	MaxAuthorNameLength = 200
	
	// MaxModulePathLength is the maximum allowed length for Go module paths
	MaxModulePathLength = 512
)

// File System Constants
const (
	// SecureDirPerm is the secure permission for directories (owner: rwx, group: r-x, other: none)
	SecureDirPerm = 0750
	
	// SecureFilePerm is the secure permission for files (owner: rw, group: none, other: none)
	SecureFilePerm = 0600
	
	// TempDirPrefix is the prefix for temporary directories
	TempDirPrefix = "porter-template-*"
)

// Git and VCS Constants
const (
	// GitCloneDepth is the depth for git clone operations
	GitCloneDepth = "1"
	
	// AllowedSchemes are the URL schemes allowed for template URLs
	AllowedSchemesHTTPS = "https"
	AllowedSchemesGit   = "git"
	AllowedSchemesSSH   = "ssh"
)

// Default Values
const (
	// DefaultComplianceLevel is the default compliance level for generated mixins
	DefaultComplianceLevel = "basic"
	
	// DefaultLicense is the default license for generated mixins
	DefaultLicense = "Apache-2.0"
	
	// DefaultModulePrefix is the default prefix for Go module paths
	DefaultModulePrefix = "github.com/getporter/"
	
	// DefaultMainBranch is the default main branch name
	DefaultMainBranch = "main"
)

// Container and Registry Constants
const (
	// DefaultImageRepo is the default container image repository
	DefaultImageRepo = "ghcr.io/mchorfa/porter-skeletor"
	
	// ContainerPlatformAMD64 is the AMD64 platform identifier
	ContainerPlatformAMD64 = "linux/amd64"
	
	// ContainerPlatformARM64 is the ARM64 platform identifier
	ContainerPlatformARM64 = "linux/arm64"
)

// Command Timeouts (in milliseconds)
const (
	// DefaultCommandTimeout is the default timeout for command execution
	DefaultCommandTimeout = 120000 // 2 minutes
	
	// MaxCommandTimeout is the maximum allowed timeout for command execution
	MaxCommandTimeout = 600000 // 10 minutes
	
	// LintCommandTimeout is the timeout for linting commands
	LintCommandTimeout = 300000 // 5 minutes
)

// Error Messages and Templates
const (
	// ErrInvalidMixinName is the error message for invalid mixin names
	ErrInvalidMixinName = "mixin name must contain only lowercase letters, numbers, and hyphens"
	
	// ErrMixinNameTooLong is the error message for mixin names that are too long
	ErrMixinNameTooLong = "mixin name too long (max %d characters)"
	
	// ErrPathTraversal is the error message for path traversal attacks
	ErrPathTraversal = "path contains path traversal sequences"
	
	// ErrUnsupportedScheme is the error message for unsupported URL schemes
	ErrUnsupportedScheme = "unsupported URL scheme '%s', allowed schemes: https, git, ssh"
)

// Reserved Names (cannot be used as mixin names)
var ReservedMixinNames = []string{
	"con", "prn", "aux", "nul", // Windows reserved
	"porter", "mixin", "skeletor", // Application reserved
	"test", "main", "cmd", "pkg", // Go reserved
}

// System Directories (cannot be used as output paths for security)
var SystemDirectories = []string{
	"/etc", "/usr", "/bin", "/sbin", "/var", "/sys", "/proc", "/dev",
}

// Allowed Licenses for generated mixins
var AllowedLicenses = []string{
	"Apache-2.0", "MIT", "GPL-3.0",
}

// Compliance Levels
var ComplianceLevels = []string{
	"basic", "slsa-l1", "slsa-l3",
}

// Enterprise Feature Categories
var SecurityFeatures = []string{
	"input_validation", "rate_limiting", "secure_headers", "vulnerability_scanning", "policy_enforcement",
}

var ComplianceFrameworks = []string{
	"soc2", "gdpr", "hipaa", "pci_dss",
}

var AuthFeatures = []string{
	"rbac", "ldap", "sso", "mfa", "vault", "session_management",
}

var ObservabilityFeatures = []string{
	"apm", "infrastructure", "custom_metrics", "health_checks", "opentelemetry", "audit_logging", "tracing",
}

// Suspicious Patterns for security validation
var SuspiciousPatterns = []string{
	";", "|", "&", "$", "`", "$(", "${", "&&", "||",
	"<", ">", "\"", "'", "\n", "\r", "\t",
}

// Dangerous Script Patterns
var DangerousScriptPatterns = []string{
	"<script", "javascript:", "<?php", "<%", "%>",
}