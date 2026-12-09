package template

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	fetchTemplateFilesFromGitFunc = fetchTemplateFilesFromGit
	getCurrentModuleFunc          = GetCurrentModule
	validateModuleStructureFunc   = ValidateModuleStructure
	mkdirAllFunc                  = os.MkdirAll
	writeFileFunc                 = os.WriteFile
	statFunc                      = os.Stat
	addModuleFieldFunc            = AddModuleField
	addModuleInitFunc             = AddModuleInit
	addRouteRegistrationFunc      = AddRouteRegistration
	updateKeyObjectFunc           = updateKeyObject
	fixAllImportsFunc             = FixAllImports
)

func AddGoDomainFromLink(project string, moduleName string, domainName string, repoURL string) error {
	domainName = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(domainName), " ", ""))
	sourceModule := GetModuleNameFromRepo(repoURL)
	templateFiles, err := fetchTemplateFilesFromGitFunc(repoURL, domainName)
	if err != nil {
		return fmt.Errorf("fetch templates: %w", err)
	}
	fmt.Printf("Found %d template files\n", len(templateFiles))
	return addGoDomainFromTemplates(project, moduleName, domainName, sourceModule, templateFiles)
}

func AddGoDomainFromPath(project string, moduleName string, domainName string, sourcePath string) error {
	domainName = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(domainName), " ", ""))
	sourcePath, err := filepath.Abs(sourcePath)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return fmt.Errorf("source path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("source path must be a directory")
	}
	sourceModule, err := GetModuleNameFromPath(sourcePath)
	if err != nil {
		return fmt.Errorf("detect source module: %w", err)
	}
	templateFiles, err := fetchTemplateFilesFromPath(sourcePath, domainName)
	if err != nil {
		return fmt.Errorf("fetch local templates: %w", err)
	}
	fmt.Printf("Found %d template files\n", len(templateFiles))
	return addGoDomainFromTemplates(project, moduleName, domainName, sourceModule, templateFiles)
}
