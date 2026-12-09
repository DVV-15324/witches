package cmd

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

func TestWitchesInit_Success(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.WriteFile("witches.env", []byte("DB_DRIVER=postgres"), 0644)

	err := WitchesInit("postgres")
	assert.NoError(t, err)

	_, err = os.Stat("main.go")
	assert.NoError(t, err)
}

func TestWitchesInit_NoEnvFile(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	err := WitchesInit("postgres")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "witches.env not found")
}

func TestWitchesInit_EnvExists(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile("witches.env", []byte("test"), 0644)
	assert.NoError(t, err)

	err = WitchesInit("postgres")

	assert.NoError(t, err)
}

func TestWitchesInit_GetWorkingDirectoryFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		"witches.env",
		[]byte("DB_DRIVER=postgres"),
		0644,
	)
	assert.NoError(t, err)

	originalGetwd := getwdWitchesInit
	defer func() {
		getwdWitchesInit = originalGetwd
	}()

	getwdWitchesInit = func() (string, error) {
		return "", errors.New("mock getwd error")
	}

	err = WitchesInit("postgres")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"get working directory: mock getwd error",
	)
}

func TestWitchesInit_CreateTemplateFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		"witches.env",
		[]byte("DB_DRIVER=postgres"),
		0644,
	)
	assert.NoError(t, err)

	originalInit := initWitchesInit
	defer func() {
		initWitchesInit = originalInit
	}()

	initWitchesInit = func(
		moduleName string,
		DBdriver string,
	) error {
		return errors.New("mock create template error")
	}

	err = WitchesInit("postgres")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"create template: mock create template error",
	)
}
func TestWitchesInit_StatEnvFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	originalStat := statWitchesInit
	defer func() {
		statWitchesInit = originalStat
	}()

	statWitchesInit = func(path string) (os.FileInfo, error) {
		return nil, errors.New("mock stat error")
	}

	err = WitchesInit("postgres")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"stat witches.env: mock stat error",
	)
}

func TestWitchesInit_PassCorrectArguments(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		"witches.env",
		[]byte("DB_DRIVER=postgres"),
		0644,
	)
	assert.NoError(t, err)

	originalInit := initWitchesInit
	defer func() {
		initWitchesInit = originalInit
	}()

	var gotModuleName string
	var gotDBDriver string

	initWitchesInit = func(
		moduleName string,
		DBdriver string,
	) error {
		gotModuleName = moduleName
		gotDBDriver = DBdriver
		return nil
	}

	err = WitchesInit("postgres")

	assert.NoError(t, err)
	assert.Equal(t, filepath.Base(tmpDir), gotModuleName)
	assert.Equal(t, "postgres", gotDBDriver)
}
