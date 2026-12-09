package cmd

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func TestWitchesLink_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module captain"), 0644)
	os.MkdirAll("cmd/server/routers", 0755)
	os.MkdirAll("internal/shared/domain", 0755)
	os.MkdirAll("internal/shared/utils", 0755)

	os.WriteFile("cmd/server/routers/modules.go", []byte(`package routers
type Modules struct{}
func (m *Modules) Init() *Modules { return &Modules{} }`), 0644)

	os.WriteFile("cmd/server/routers/routers.go", []byte(`package routers
func SetupRoutes() error { return nil }`), 0644)

	os.WriteFile("internal/shared/utils/key_object.go", []byte(`package utils
var (ObjectDefault int64 = 0)`), 0644)

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.NoError(t, err)

	_, err = os.Stat("internal/book/module.go")
	assert.NoError(t, err)
}

func TestWitchesLink_NoGoMod(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "go.mod not found")
}

func TestWitchesLink_GetWorkingDirectoryFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		"go.mod",
		[]byte("module captain"),
		0644,
	)
	assert.NoError(t, err)

	originalGetwd := getwdWitchesLink
	defer func() {
		getwdWitchesLink = originalGetwd
	}()

	getwdWitchesLink = func() (string, error) {
		return "", errors.New("mock getwd error")
	}

	err = WitchesLink(
		"book",
		"https://github.com/DVV-15324/witches-book.git",
	)

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"get working directory: mock getwd error",
	)
}

func TestWitchesLink_LinkDomainFail(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module captain"), 0644)

	originalLink := linkWitchesLink
	defer func() { linkWitchesLink = originalLink }()

	linkWitchesLink = func(projectPath, moduleName, domainName, repoURL string) error {
		return errors.New("mock link domain error")
	}

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.Error(t, err)
	assert.EqualError(t, err, "link domain: mock link domain error")
}
func TestWitchesLink_DomainExists(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}
func TestWitchesLink_GetModuleNameFail(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module captain"), 0644)

	originalGetModuleName := getModuleNameLink
	defer func() { getModuleNameLink = originalGetModuleName }()

	// Mock hàm lấy module name để giả lập lỗi
	getModuleNameLink = func() (string, error) {
		return "", errors.New("mock get module name error")
	}

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.Error(t, err)
	assert.EqualError(t, err, "get module name: mock get module name error")
}

func TestWitchesLink_StatGoModFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	originalStat := statWitchesLink
	defer func() {
		statWitchesLink = originalStat
	}()

	statWitchesLink = func(path string) (os.FileInfo, error) {
		return nil, errors.New("mock stat error")
	}

	err = WitchesLink("user", "https://github.com/example/user")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"stat go.mod: mock stat error",
	)
}
