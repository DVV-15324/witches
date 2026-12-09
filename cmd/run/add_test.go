package cmd

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

func TestWitchesAdd_Success(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("cmd/server/routers", 0755)
	os.MkdirAll("internal/shared/domain", 0755)
	os.MkdirAll("internal/shared/utils", 0755)

	err := WitchesAdd("user", "postgres")
	assert.NoError(t, err)

	_, err = os.Stat("internal/user/module.go")
	assert.NoError(t, err)
}

func TestWitchesAdd_NoGoMod(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	err := WitchesAdd("user", "postgres")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "go.mod not found")
}

func TestWitchesAdd_DomainExists(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/user", 0755)

	err := WitchesAdd("user", "postgres")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}
func TestWitchesAdd_GetWorkingDirectoryFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)

	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		filepath.Join(tmpDir, "go.mod"),
		[]byte("module test"),
		0644,
	)
	assert.NoError(t, err)

	// Lưu function thật
	originalGetwd := getwdWitchesAdd

	// Khôi phục sau test
	defer func() {
		getwdWitchesAdd = originalGetwd
	}()

	// Mock function
	getwdWitchesAdd = func() (string, error) {
		return "", errors.New("mock getwd error")
	}

	err = WitchesAdd("user", "postgres")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"get working directory: mock getwd error",
	)
}

func TestWitchesAdd_AddModuleFail(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	originalAddModule := addModule
	defer func() { addModule = originalAddModule }()

	addModule = func(projectPath, projectName, moduleName, DBdriver string) error {
		return errors.New("mock add module error")
	}

	err := WitchesAdd("user", "postgres")
	assert.Error(t, err)
	assert.EqualError(t, err, "add module: mock add module error")
}
func TestWitchesAdd_GetModuleNameFail(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	originalGetModuleName := getModuleNameAdd
	defer func() { getModuleNameAdd = originalGetModuleName }()

	getModuleNameAdd = func() (string, error) {
		return "", errors.New("mock get module name error")
	}

	err := WitchesAdd("user", "postgres")
	assert.Error(t, err)
	assert.EqualError(t, err, "get module name: mock get module name error")
}

func TestValidateModuleName(t *testing.T) {
	tests := []struct {
		name        string
		moduleName  string
		expectError bool
	}{
		{
			name:        "Valid lowercase",
			moduleName:  "user",
			expectError: false,
		},
		{
			name:        "Valid uppercase",
			moduleName:  "User",
			expectError: false,
		},
		{
			name:        "Valid underscore",
			moduleName:  "user_profile",
			expectError: false,
		},
		{
			name:        "Valid numbers",
			moduleName:  "user123",
			expectError: false,
		},
		{
			name:        "Empty module name",
			moduleName:  "",
			expectError: true,
		},
		{
			name:        "Contains hyphen",
			moduleName:  "user-profile",
			expectError: true,
		},
		{
			name:        "Contains special character",
			moduleName:  "user@profile",
			expectError: true,
		},
		{
			name:        "Contains whitespace",
			moduleName:  "user profile",
			expectError: true,
		},
		{
			name:        "Contains dot",
			moduleName:  "user.profile",
			expectError: true,
		},
		{
			name:        "Contains slash",
			moduleName:  "user/profile",
			expectError: true,
		},
		{
			name:        "Contains unicode",
			moduleName:  "người_dùng",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateModuleName(tt.moduleName)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
func TestWitchesAdd_InvalidModuleName(t *testing.T) {
	tests := []struct {
		name       string
		moduleName string
	}{
		{
			name:       "Empty module name",
			moduleName: "",
		},
		{
			name:       "Contains special character",
			moduleName: "user@123",
		},
		{
			name:       "Contains whitespace",
			moduleName: "user profile",
		},
		{
			name:       "Contains slash",
			moduleName: "user/profile",
		},
		{
			name:       "Contains hyphen",
			moduleName: "user-profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WitchesAdd(tt.moduleName, "postgres")

			assert.Error(t, err)
			assert.Contains(t, err.Error(), "module name")
		})
	}
}
