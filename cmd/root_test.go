package cmd

import (
	"errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"testing"
)

func TestVersion(t *testing.T) {
	rootCmd.SetArgs([]string{"--version"})
	err := rootCmd.Execute()
	assert.NoError(t, err)
}
func TestRootCmd(t *testing.T) {
	cmd := rootCmd

	assert.Equal(t, "witches", cmd.Use)
	assert.Contains(t, cmd.Version, "v1.1.2")
	assert.NotNil(t, cmd.Run)
	assert.NotEmpty(t, cmd.Short)
}

func TestRootCmd_Run(t *testing.T) {
	assert.NotPanics(t, func() {
		rootCmd.Run(rootCmd, []string{})
	})
}

func TestExecute(t *testing.T) {
	assert.NotNil(t, rootCmd)
}
func TestExecute_Success(t *testing.T) {
	originalExit := exitFunc
	defer func() {
		exitFunc = originalExit
	}()

	called := false

	exitFunc = func(code int) {
		called = true
	}

	err := executeRoot()

	require.NoError(t, err)
	assert.False(t, called)
}

func TestExecute_Error(t *testing.T) {
	originalExit := exitFunc
	originalExecute := executeRoot

	defer func() {
		exitFunc = originalExit
		executeRoot = originalExecute
	}()

	expectedErr := errors.New("execution failed")

	executeRoot = func() error {
		return expectedErr
	}

	exitCode := 0

	exitFunc = func(code int) {
		exitCode = code
	}

	Execute()

	assert.Equal(t, 1, exitCode)
}
func TestExecute_Help(t *testing.T) {
	rootCmd.SetArgs([]string{"--help"})
	err := rootCmd.Execute()
	assert.NoError(t, err)
}
