package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func skipConfirmRemove(t *testing.T) {
	t.Helper()
	prev := skipConfirmWitchesRemove
	skipConfirmWitchesRemove = true
	t.Cleanup(func() { skipConfirmWitchesRemove = prev })
}

func TestWitchesRemove_Success(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)
	os.MkdirAll("cmd/server/routers", 0755)

	err := WitchesRemove("book")
	assert.NoError(t, err)

	_, err = os.Stat("internal/book")
	assert.Error(t, err)
}

func TestWitchesRemove_NoGoMod(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	err := WitchesRemove("book")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "go.mod not found")
}

func TestWitchesRemove_DomainNotExists(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	err := WitchesRemove("book")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestWitchesRemove_StatGoModFail(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	originalStat := statWitchesRemove
	defer func() { statWitchesRemove = originalStat }()

	statWitchesRemove = func(path string) (os.FileInfo, error) {
		return nil, errors.New("mock stat error")
	}

	err = WitchesRemove("book")

	assert.Error(t, err)
	assert.EqualError(t, err, "stat go.mod: mock stat error")
}

func TestWitchesRemove_GetWorkingDirectoryFail(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))
	assert.NoError(t, os.WriteFile("go.mod", []byte("module test"), 0644))
	assert.NoError(t, os.MkdirAll(filepath.Join("internal", "book"), 0755))

	originalGetwd := getwdWitchesRemove
	defer func() { getwdWitchesRemove = originalGetwd }()

	getwdWitchesRemove = func() (string, error) {
		return "", errors.New("mock getwd error")
	}

	err = WitchesRemove("book")

	assert.Error(t, err)
	assert.EqualError(t, err, "get working directory: mock getwd error")
}

func TestWitchesRemove_RollbackDomainFail(t *testing.T) {
	skipConfirmRemove(t)
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))
	assert.NoError(t, os.WriteFile("go.mod", []byte("module test"), 0644))
	assert.NoError(t, os.MkdirAll(filepath.Join("internal", "book"), 0755))

	originalLink := linkWitchesRemove
	defer func() { linkWitchesRemove = originalLink }()

	linkWitchesRemove = func(projectPath, moduleName, domainName string) error {
		return errors.New("mock rollback error")
	}

	err = WitchesRemove("book")

	assert.Error(t, err)
	assert.EqualError(t, err, "remove module: mock rollback error")
}

func TestWitchesRemove_Cancelled(t *testing.T) {
	// mock stdin trả về "n"
	prevReader := stdinWitchesRemove
	stdinWitchesRemove = strings.NewReader("n\n")
	defer func() { stdinWitchesRemove = prevReader }()

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)

	err := WitchesRemove("book")

	assert.Error(t, err)
	assert.EqualError(t, err, "remove cancelled")
}

func TestWitchesRemove_Confirmed(t *testing.T) {
	prevReader := stdinWitchesRemove
	stdinWitchesRemove = strings.NewReader("yes\n")
	defer func() { stdinWitchesRemove = prevReader }()

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)
	os.MkdirAll("cmd/server/routers", 0755)

	err := WitchesRemove("book")

	assert.NoError(t, err)
}

func TestWitchesRemove_GetModuleNameFail(t *testing.T) {
	skipConfirmRemove(t)

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)

	originalGetModuleName := getModuleNameRemove
	defer func() { getModuleNameRemove = originalGetModuleName }()

	getModuleNameRemove = func() (string, error) {
		return "", errors.New("mock get module name error")
	}

	err := WitchesRemove("book")

	assert.Error(t, err)
	assert.EqualError(t, err, "get module name: mock get module name error")
}
