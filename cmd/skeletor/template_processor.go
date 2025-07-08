package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"text/template"
)

// ConditionalPathResolver handles conditional path logic for template processing
type ConditionalPathResolver struct {
	conditionalPaths map[string]string
	templateRoot     string
	tmplFS           fs.FS
}

// NewConditionalPathResolver creates a new conditional path resolver
func NewConditionalPathResolver(tmplFS fs.FS, templateRoot string, conditionalPaths map[string]string) *ConditionalPathResolver {
	return &ConditionalPathResolver{
		conditionalPaths: conditionalPaths,
		templateRoot:     templateRoot,
		tmplFS:           tmplFS,
	}
}

// ResolveSourcePath resolves conditional source paths and returns the actual source path and file info
func (cpr *ConditionalPathResolver) ResolveSourcePath(originalPath, destRelPath string, data map[string]interface{}) (sourcePath string, fileInfo fs.FileInfo, skip bool, err error) {
	sourcePath = originalPath // Default source is the original path walked

	// Get initial FileInfo using the original path
	fileInfo, err = fs.Stat(cpr.tmplFS, sourcePath)
	if err != nil {
		err = fmt.Errorf("could not get FileInfo for %s: %w", sourcePath, err)
		return
	}

	// Check if there's a conditional path for this destination
	sourceTemplateStr, hasConditionalPath := cpr.conditionalPaths[destRelPath]
	if !hasConditionalPath {
		return // No conditional path, use original
	}

	// Process conditional path template
	evaluatedPath, skip, err := cpr.evaluateConditionalPath(sourceTemplateStr, destRelPath, data)
	if err != nil || skip {
		return
	}

	// Construct the actual source path within the FS
	sourcePath = cpr.constructSourcePath(evaluatedPath)

	// Verify the conditional path exists
	newInfo, err := fs.Stat(cpr.tmplFS, sourcePath)
	if err != nil {
		fmt.Printf("  Warning: Conditional source path %s (evaluated from %s) for destination %s does not exist in FS. Skipping.\n", 
			sourcePath, evaluatedPath, destRelPath)
		skip = true
		err = nil // Treat as skip, not error
		return    // Return original fileInfo
	}
	
	fileInfo = newInfo // Update fileInfo ONLY if conditional path is valid
	return
}

// evaluateConditionalPath evaluates a conditional path template string
func (cpr *ConditionalPathResolver) evaluateConditionalPath(templateStr, destRelPath string, data map[string]interface{}) (evaluatedPath string, skip bool, err error) {
	tmpl, err := template.New("sourcePathCondition").Parse(templateStr)
	if err != nil {
		err = fmt.Errorf("failed to parse conditional source path template for destination %s: %w", destRelPath, err)
		return
	}

	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, data); err != nil {
		err = fmt.Errorf("failed to execute conditional source path template for destination %s: %w", destRelPath, err)
		return
	}
	
	evaluatedPath = buf.String()
	if evaluatedPath == "" {
		fmt.Printf("  Skipping destination %s (conditional source path evaluated to empty)\n", destRelPath)
		skip = true
	}
	
	return
}

// constructSourcePath constructs the actual source path within the filesystem
func (cpr *ConditionalPathResolver) constructSourcePath(evaluatedPath string) string {
	if cpr.templateRoot != "." {
		return filepath.Join(cpr.templateRoot, evaluatedPath)
	}
	
	// When templateRoot is ".", evaluatedPath is relative to the embedded root,
	// but needs to be prefixed with "template/" to match the actual embedded path.
	// This assumes conditional paths always resolve to something inside "template/".
	return filepath.Join("template", evaluatedPath)
}

// PathCalculator handles destination path calculation and filtering
type PathCalculator struct {
	templateRoot    string
	ignorePatterns  []string
}

// NewPathCalculator creates a new path calculator
func NewPathCalculator(templateRoot string, ignorePatterns []string) *PathCalculator {
	return &PathCalculator{
		templateRoot:   templateRoot,
		ignorePatterns: ignorePatterns,
	}
}

// CalculateDestPath determines the relative destination path and if it should be skipped
func (pc *PathCalculator) CalculateDestPath(originalPath string) (destRelPath string, skip bool) {
	// Calculate path relative to the template structure's root
	destRelPath = originalPath
	if pc.templateRoot != "." && strings.HasPrefix(originalPath, pc.templateRoot+"/") {
		destRelPath = strings.TrimPrefix(originalPath, pc.templateRoot+"/")
	} else if originalPath == pc.templateRoot || originalPath == "." {
		// Skip the root directory itself (".") or the specified templateRoot
		return "", true
	} else {
		// Path doesn't match expected structure, treat as relative path directly
		destRelPath = originalPath
	}

	// Skip template.json (check against original path within FS)
	if originalPath == filepath.Join(pc.templateRoot, "template.json") {
		return "", true
	}

	// Skip .git directory
	if strings.Contains(originalPath, ".git") {
		return "", true
	}

	// Skip ignored files/dirs based on patterns (using original path relative to FS root)
	for _, pattern := range pc.ignorePatterns {
		matched, _ := filepath.Match(pattern, originalPath) // Ignore match error for simplicity here
		if matched {
			return "", true
		}
	}

	return destRelPath, false
}

// DestPathProcessor handles destination path templating
type DestPathProcessor struct {
	outputDir string
}

// NewDestPathProcessor creates a new destination path processor
func NewDestPathProcessor(outputDir string) *DestPathProcessor {
	return &DestPathProcessor{
		outputDir: outputDir,
	}
}

// ProcessDestPath processes the relative destination path with template data
func (dpp *DestPathProcessor) ProcessDestPath(destRelPath string, data map[string]interface{}) (string, error) {
	destPathTemplate, err := template.New("destPath").Parse(destRelPath)
	if err != nil {
		return "", fmt.Errorf("failed to parse destination path template for %s: %w", destRelPath, err)
	}
	
	var destPathBuf bytes.Buffer
	if err := destPathTemplate.Execute(&destPathBuf, data); err != nil {
		return "", fmt.Errorf("failed to execute destination path template for %s: %w", destRelPath, err)
	}
	
	processedDestRelPath := strings.TrimSuffix(destPathBuf.String(), ".tmpl")

	if processedDestRelPath == "" {
		fmt.Printf("  Skipping empty destination path derived from %s\n", destRelPath)
		return "", nil // Return empty string to indicate skip
	}

	return filepath.Join(dpp.outputDir, processedDestRelPath), nil
}

// TemplateContentProcessor handles file content templating
type TemplateContentProcessor struct {
	funcMap template.FuncMap
}

// NewTemplateContentProcessor creates a new template content processor
func NewTemplateContentProcessor(funcMap template.FuncMap) *TemplateContentProcessor {
	return &TemplateContentProcessor{
		funcMap: funcMap,
	}
}

// ProcessContent processes file content through templating if it's a .tmpl file
func (tcp *TemplateContentProcessor) ProcessContent(content []byte, sourcePath, destFileName string, data map[string]interface{}) (string, error) {
	processedContent := string(content)

	// Process as template only if it had .tmpl extension
	if strings.HasSuffix(sourcePath, ".tmpl") {
		tmpl, err := template.New(destFileName).Funcs(tcp.funcMap).Parse(string(content))
		if err != nil {
			return "", fmt.Errorf("failed to parse content template for %s (source %s): %w", destFileName, sourcePath, err)
		}
		
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return "", fmt.Errorf("failed to execute content template for %s (source %s): %w", destFileName, sourcePath, err)
		}
		processedContent = buf.String()
	}

	// Apply Go-specific replacements
	processedContent = applyGoSpecificReplacements(processedContent, destFileName, data)

	return processedContent, nil
}