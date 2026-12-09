package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
func TestWitchesLinkPath(t *testing.T) {
	oldGetModuleName := getModuleNameLink

	getModuleNameLink = func() (string, error) {
		return "github.com/test/project", nil
	}

	t.Cleanup(func() {
		getModuleNameLink = oldGetModuleName
	})
	t.Run("go.mod not found", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		statWitchesLink = func(path string) (os.FileInfo, error) {
			return nil, os.ErrNotExist
		}

		err := WitchesLinkPath("users", t.TempDir())

		require.EqualError(t, err, "go.mod not found")
	})

	t.Run("stat go.mod error", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		expectedErr := errors.New("permission denied")

		statWitchesLink = func(path string) (os.FileInfo, error) {
			return nil, expectedErr
		}

		err := WitchesLinkPath("users", t.TempDir())

		require.ErrorContains(t, err, "stat go.mod")
		require.ErrorIs(t, err, expectedErr)
	})

	t.Run("domain already exists", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		info, err := os.Stat(t.TempDir())
		require.NoError(t, err)

		statWitchesLink = func(path string) (os.FileInfo, error) {
			if path == "go.mod" {
				return info, nil
			}

			if path == filepath.Join("internal", "users") {
				return info, nil
			}

			return nil, os.ErrNotExist
		}

		err = WitchesLinkPath("users", t.TempDir())

		require.EqualError(t, err, "domain 'users' already exists")
	})

	t.Run("stat domain error", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		info, err := os.Stat(t.TempDir())
		require.NoError(t, err)

		expectedErr := errors.New("stat domain failed")

		statWitchesLink = func(path string) (os.FileInfo, error) {
			if path == "go.mod" {
				return info, nil
			}

			if path == filepath.Join("internal", "users") {
				return nil, expectedErr
			}

			return nil, os.ErrNotExist
		}

		err = WitchesLinkPath("users", t.TempDir())

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "stat domain")
	})

	t.Run("source path does not exist", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		info, err := os.Stat(t.TempDir())
		require.NoError(t, err)

		statWitchesLink = func(path string) (os.FileInfo, error) {
			if path == "go.mod" {
				return info, nil
			}

			// Domain chưa tồn tại
			if path == filepath.Join("internal", "users") {
				return nil, os.ErrNotExist
			}

			return nil, os.ErrNotExist
		}

		err = WitchesLinkPath(
			"users",
			filepath.Join(t.TempDir(), "not-exist"),
		)

		require.ErrorContains(t, err, "source path does not exist")
	})

	t.Run("source path is not directory", func(t *testing.T) {
		oldStat := statWitchesLink
		t.Cleanup(func() {
			statWitchesLink = oldStat
		})

		info, err := os.Stat(t.TempDir())
		require.NoError(t, err)

		statWitchesLink = func(path string) (os.FileInfo, error) {
			if path == "go.mod" {
				return info, nil
			}

			// Domain chưa tồn tại
			if path == filepath.Join("internal", "users") {
				return nil, os.ErrNotExist
			}

			return nil, os.ErrNotExist
		}

		sourceFile := filepath.Join(t.TempDir(), "file.go")
		require.NoError(t, os.WriteFile(sourceFile, []byte("package main"), 0644))

		err = WitchesLinkPath("users", sourceFile)

		require.EqualError(t, err, "source path must be a directory")
	})
}
func TestWitchesLinkPath_GetwdError(t *testing.T) {
	oldGetModuleName := getModuleNameLink
	oldStat := statWitchesLink
	oldGetwd := getwdWitchesLink

	t.Cleanup(func() {
		getModuleNameLink = oldGetModuleName
		statWitchesLink = oldStat
		getwdWitchesLink = oldGetwd
	})

	getModuleNameLink = func() (string, error) {
		return "github.com/test/project", nil
	}

	info, err := os.Stat(t.TempDir())
	require.NoError(t, err)

	statWitchesLink = func(path string) (os.FileInfo, error) {
		if path == "go.mod" {
			return info, nil
		}

		// Domain chưa tồn tại để tiếp tục chạy.
		if path == filepath.Join("internal", "users") {
			return nil, os.ErrNotExist
		}

		return nil, os.ErrNotExist
	}

	expectedErr := errors.New("getwd failed")

	getwdWitchesLink = func() (string, error) {
		return "", expectedErr
	}

	err = WitchesLinkPath("users", t.TempDir())

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "get working directory")
}
func TestWitchesLinkPath_AbsError(t *testing.T) {
	oldStat := statWitchesLink
	oldAbs := absWitchesLink

	t.Cleanup(func() {
		statWitchesLink = oldStat
		absWitchesLink = oldAbs
	})

	info, err := os.Stat(t.TempDir())
	require.NoError(t, err)

	statWitchesLink = func(path string) (os.FileInfo, error) {
		if path == "go.mod" {
			return info, nil
		}
		return nil, os.ErrNotExist
	}

	expectedErr := errors.New("abs failed")

	absWitchesLink = func(path string) (string, error) {
		return "", expectedErr
	}

	err = WitchesLinkPath("users", t.TempDir())

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "resolve source path")
}
func TestWitchesLinkPath_ModuleNameError(t *testing.T) {
	oldStat := statWitchesLink
	oldGetModuleName := getModuleNameLink

	t.Cleanup(func() {
		statWitchesLink = oldStat
		getModuleNameLink = oldGetModuleName
	})

	info, err := os.Stat(t.TempDir())
	require.NoError(t, err)

	statWitchesLink = func(path string) (os.FileInfo, error) {
		if path == "go.mod" {
			return info, nil
		}
		return nil, os.ErrNotExist
	}

	expectedErr := errors.New("module name failed")

	getModuleNameLink = func() (string, error) {
		return "", expectedErr
	}

	err = WitchesLinkPath("users", t.TempDir())

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "get module name")
}
func TestWitchesLinkPath_LinkError(t *testing.T) {
	oldStat := statWitchesLink
	oldGetwd := getwdWitchesLink
	oldGetModuleName := getModuleNameLink
	oldLink := linkWitchesPath

	t.Cleanup(func() {
		statWitchesLink = oldStat
		getwdWitchesLink = oldGetwd
		getModuleNameLink = oldGetModuleName
		linkWitchesPath = oldLink
	})

	info, err := os.Stat(t.TempDir())
	require.NoError(t, err)

	statWitchesLink = func(path string) (os.FileInfo, error) {
		if path == "go.mod" {
			return info, nil
		}
		return nil, os.ErrNotExist
	}

	getwdWitchesLink = func() (string, error) {
		return "/project", nil
	}

	getModuleNameLink = func() (string, error) {
		return "github.com/test/project", nil
	}

	expectedErr := errors.New("link failed")

	linkWitchesPath = func(
		projectPath, moduleName, domainName, sourcePath string,
	) error {
		return expectedErr
	}

	sourceDir := t.TempDir()

	err = WitchesLinkPath("users", sourceDir)

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "link domain")
}
func TestWitchesLinkPath_Success(t *testing.T) {
	oldStat := statWitchesLink
	oldGetwd := getwdWitchesLink
	oldGetModuleName := getModuleNameLink
	oldLink := linkWitchesPath

	t.Cleanup(func() {
		statWitchesLink = oldStat
		getwdWitchesLink = oldGetwd
		getModuleNameLink = oldGetModuleName
		linkWitchesPath = oldLink
	})

	info, err := os.Stat(t.TempDir())
	require.NoError(t, err)

	sourceDir := t.TempDir()

	statWitchesLink = func(path string) (os.FileInfo, error) {
		if path == "go.mod" {
			return info, nil
		}
		return nil, os.ErrNotExist
	}

	getwdWitchesLink = func() (string, error) {
		return "/project", nil
	}

	getModuleNameLink = func() (string, error) {
		return "github.com/test/project", nil
	}

	called := false

	linkWitchesPath = func(
		projectPath, moduleName, domainName, sourcePath string,
	) error {
		called = true

		assert.Equal(t, "/project", projectPath)
		assert.Equal(t, "github.com/test/project", moduleName)
		assert.Equal(t, "users", domainName)

		expectedPath, err := filepath.Abs(sourceDir)
		require.NoError(t, err)
		assert.Equal(t, expectedPath, sourcePath)

		return nil
	}

	err = WitchesLinkPath("users", sourceDir)

	require.NoError(t, err)
	assert.True(t, called)
}
