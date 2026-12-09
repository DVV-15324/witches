package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	cmd_utils "github.com/DVV-15324/witches/cmd/utils"
	templates "github.com/DVV-15324/witches/pkg/core/templates"
)

var absWitchesLink = filepath.Abs
var statSourcePathWitches = os.Stat
var statWitchesLink = os.Stat
var getwdWitchesLink = os.Getwd
var linkWitchesLink = templates.AddGoDomainFromLink
var getModuleNameLink = cmd_utils.GetModuleGoName
var linkWitchesPath = templates.AddGoDomainFromPath

func WitchesLink(domainName, repoURL string) error {
	_, err := statWitchesLink("go.mod")
	if os.IsNotExist(err) {
		return fmt.Errorf("go.mod not found")
	}
	if err != nil {
		return fmt.Errorf("stat go.mod: %w", err)
	}
	domainPath := filepath.Join("internal", domainName)
	if _, err := statWitchesLink(domainPath); err == nil {
		return fmt.Errorf("domain '%s' already exists", domainName)
	}
	projectPath, err := getwdWitchesLink()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}
	moduleName, err := getModuleNameLink()
	if err != nil {
		return fmt.Errorf("get module name: %w", err)
	}
	if err := linkWitchesLink(projectPath, moduleName, domainName, repoURL); err != nil {
		return fmt.Errorf("link domain: %w", err)
	}
	return nil
}

func WitchesLinkPath(domainName string, sourcePath string) error {
	_, err := statWitchesLink("go.mod")
	if os.IsNotExist(err) {
		return fmt.Errorf("go.mod not found")
	}
	if err != nil {
		return fmt.Errorf("stat go.mod: %w", err)
	}
	domainPath := filepath.Join("internal", domainName)
	if _, err := statWitchesLink(domainPath); err == nil {
		return fmt.Errorf("domain '%s' already exists", domainName)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat domain: %w", err)
	}
	sourcePath, err = absWitchesLink(sourcePath)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}
	sourceInfo, err := statSourcePathWitches(sourcePath)
	if err != nil {
		return fmt.Errorf("source path does not exist: %w", err)
	}
	if !sourceInfo.IsDir() {
		return fmt.Errorf("source path must be a directory")
	}
	projectPath, err := getwdWitchesLink()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}
	moduleName, err := getModuleNameLink()
	if err != nil {
		return fmt.Errorf("get module name: %w", err)
	}
	if err := linkWitchesPath(projectPath, moduleName, domainName, sourcePath); err != nil {
		return fmt.Errorf("link domain: %w", err)
	}

	return nil
}
