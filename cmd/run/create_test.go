package cmd

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

type mockFileWriter struct{}

func (m *mockFileWriter) WriteString(string) (int, error) {
	return 0, errors.New("mock write error")
}

func (m *mockFileWriter) Close() error {
	return nil
}
func TestWitchesCreate_Success(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	err := WitchesCreate("test-project")
	assert.NoError(t, err)

	_, err = os.Stat("test-project/witches.env")
	assert.NoError(t, err)
}

func TestWitchesCreate_ProjectExists(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.Mkdir("existing", 0755)
	err := WitchesCreate("existing")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}
func TestWitchesCreate_EnvExists(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	originalStat := statWitchesCreate
	defer func() {
		statWitchesCreate = originalStat
	}()

	statWitchesCreate = func(path string) (os.FileInfo, error) {
		if filepath.Base(path) == "test-project" {
			return nil, os.ErrNotExist
		}

		return nil, nil
	}

	err = WitchesCreate("test-project")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"file 'witches.env' already exists in 'test-project'",
	)
}

func TestWitchesCreate_OpenFileFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	originalOpenFile := openFileWitchesCreate
	defer func() {
		openFileWitchesCreate = originalOpenFile
	}()

	openFileWitchesCreate = func(
		name string,
		flag int,
		perm os.FileMode,
	) (fileWriter, error) {
		return nil, errors.New("mock open file error")
	}

	err = WitchesCreate("test-project")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"create witches.env: mock open file error",
	)
}
func TestWitchesCreate_WriteStringFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	originalOpenFile := openFileWitchesCreate
	defer func() {
		openFileWitchesCreate = originalOpenFile
	}()

	openFileWitchesCreate = func(
		name string,
		flag int,
		perm os.FileMode,
	) (fileWriter, error) {
		return &mockFileWriter{}, nil
	}

	err = WitchesCreate("test-project")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"write witches.env: mock write error",
	)
}
func TestWitchesCreate_MkdirAllFail(t *testing.T) {
	originalMkdirAll := mkdirAllWitchesCreate
	defer func() {
		mkdirAllWitchesCreate = originalMkdirAll
	}()

	mkdirAllWitchesCreate = func(path string, perm os.FileMode) error {
		return errors.New("mock mkdir error")
	}

	err := WitchesCreate("test-project")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"create project directory: mock mkdir error",
	)
}

func TestWitchesCreate_StatEnvFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	originalStat := statWitchesCreate
	defer func() {
		statWitchesCreate = originalStat
	}()

	statWitchesCreate = func(path string) (os.FileInfo, error) {
		if filepath.Base(path) == "test-project" {
			return nil, os.ErrNotExist
		}

		return nil, errors.New("mock stat error")
	}

	err = WitchesCreate("test-project")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"stat witches.env: mock stat error",
	)
}
