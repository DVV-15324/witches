package cmd

import (
	"errors"
	"github.com/DVV-15324/witches/cmd/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func setupCommandMocks(t *testing.T) {
	t.Helper()

	oldCreate := witchesCreate
	oldInit := witchesInit
	oldRun := witchesRun
	oldInstall := witchesInstall
	oldAdd := witchesAdd
	oldRemove := witchesRemove
	oldLink := witchesLink
	oldLinkPath := witchesLinkPath
	oldLoad := loadConfig

	t.Cleanup(func() {
		witchesCreate = oldCreate
		witchesInit = oldInit
		witchesRun = oldRun
		witchesInstall = oldInstall
		witchesAdd = oldAdd
		witchesRemove = oldRemove
		witchesLink = oldLink
		witchesLinkPath = oldLinkPath
		loadConfig = oldLoad
	})
}

func TestCreateCmd(t *testing.T) {
	setupCommandMocks(t)

	called := false
	var gotName string

	witchesCreate = func(name string) error {
		called = true
		gotName = name
		return nil
	}

	createCmd.Run(createCmd, []string{"users"})

	assert.True(t, called)
	assert.Equal(t, "users", gotName)
}

func TestInitCmd(t *testing.T) {
	setupCommandMocks(t)

	called := false
	var gotDriver string

	loadConfig = func() *utils.Config {
		return &utils.Config{DBDriver: "postgres"}
	}
	witchesInit = func(driver string) error {
		called = true
		gotDriver = driver
		return nil
	}

	initCmd.Run(initCmd, []string{})

	assert.True(t, called)
	assert.Equal(t, "postgres", gotDriver)
}

func TestRunCmd(t *testing.T) {
	setupCommandMocks(t)

	t.Run("success", func(t *testing.T) {
		witchesRun = func() error {
			return nil
		}

		err := runCmd.RunE(runCmd, []string{})
		assert.NoError(t, err)
	})

	t.Run("error", func(t *testing.T) {
		expectedErr := errors.New("run failed")
		witchesRun = func() error {
			return expectedErr
		}

		err := runCmd.RunE(runCmd, []string{})
		assert.ErrorIs(t, err, expectedErr)
	})
}

func TestInstallCmd(t *testing.T) {
	setupCommandMocks(t)

	called := false
	var gotDriver string

	loadConfig = func() *utils.Config {
		return &utils.Config{DBDriver: "postgres"}
	}
	witchesInstall = func(driver string) {
		called = true
		gotDriver = driver
	}

	installCmd.Run(installCmd, []string{})

	assert.True(t, called)
	assert.Equal(t, "postgres", gotDriver)
}

func TestAddCmd(t *testing.T) {
	setupCommandMocks(t)

	t.Run("success", func(t *testing.T) {
		called := false
		var gotName, gotDriver string

		loadConfig = func() *utils.Config {
			return &utils.Config{DBDriver: "postgres"}
		}
		witchesAdd = func(name, driver string) error {
			called = true
			gotName = name
			gotDriver = driver
			return nil
		}

		err := addCmd.RunE(addCmd, []string{"users"})

		require.NoError(t, err)
		assert.True(t, called)
		assert.Equal(t, "users", gotName)
		assert.Equal(t, "postgres", gotDriver)
	})

	t.Run("error", func(t *testing.T) {
		expectedErr := errors.New("add failed")
		witchesAdd = func(name, driver string) error {
			return expectedErr
		}

		err := addCmd.RunE(addCmd, []string{"users"})
		assert.ErrorIs(t, err, expectedErr)
	})
}

func TestRemoveCmd(t *testing.T) {
	setupCommandMocks(t)

	t.Run("success", func(t *testing.T) {
		called := false
		var gotName string

		witchesRemove = func(name string) error {
			called = true
			gotName = name
			return nil
		}

		err := removeCmd.RunE(removeCmd, []string{"users"})

		require.NoError(t, err)
		assert.True(t, called)
		assert.Equal(t, "users", gotName)
	})

	t.Run("error", func(t *testing.T) {
		expectedErr := errors.New("remove failed")
		witchesRemove = func(name string) error {
			return expectedErr
		}

		err := removeCmd.RunE(removeCmd, []string{"users"})
		assert.ErrorIs(t, err, expectedErr)
	})
}

func TestLinkCmd(t *testing.T) {
	setupCommandMocks(t)

	oldRepo, oldPath := linkRepo, linkPath
	t.Cleanup(func() {
		linkRepo = oldRepo
		linkPath = oldPath
	})

	t.Run("repo flag", func(t *testing.T) {
		linkRepo, linkPath = "https://github.com/user/repo", ""

		called := false
		witchesLink = func(domain, repo string) error {
			called = true
			assert.Equal(t, "users", domain)
			assert.Equal(t, "https://github.com/user/repo", repo)
			return nil
		}

		err := linkCmd.RunE(linkCmd, []string{"users"})
		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("path flag", func(t *testing.T) {
		linkRepo, linkPath = "", "./modules/users"

		called := false
		witchesLinkPath = func(domain, path string) error {
			called = true
			assert.Equal(t, "users", domain)
			assert.Equal(t, "./modules/users", path)
			return nil
		}

		err := linkCmd.RunE(linkCmd, []string{"users"})
		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("http source", func(t *testing.T) {
		linkRepo, linkPath = "", ""

		called := false
		witchesLink = func(domain, repo string) error {
			called = true
			assert.Equal(t, "https://github.com/user/repo", repo)
			return nil
		}

		err := linkCmd.RunE(linkCmd, []string{
			"users", "https://github.com/user/repo",
		})

		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("http source without tls", func(t *testing.T) {
		linkRepo, linkPath = "", ""

		called := false
		witchesLink = func(domain, repo string) error {
			called = true
			assert.Equal(t, "http://github.com/user/repo", repo)
			return nil
		}

		err := linkCmd.RunE(linkCmd, []string{
			"users", "http://github.com/user/repo",
		})

		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("local source", func(t *testing.T) {
		linkRepo, linkPath = "", ""

		called := false
		witchesLinkPath = func(domain, path string) error {
			called = true
			assert.Equal(t, "./modules/users", path)
			return nil
		}

		err := linkCmd.RunE(linkCmd, []string{"users", "./modules/users"})

		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("missing source", func(t *testing.T) {
		linkRepo, linkPath = "", ""

		err := linkCmd.RunE(linkCmd, []string{"users"})

		require.Error(t, err)
		assert.EqualError(t, err,
			"specify a GitHub URL or local path using --repo or --path")
	})

	t.Run("repo error", func(t *testing.T) {
		linkRepo, linkPath = "https://github.com/user/repo", ""
		expectedErr := errors.New("link failed")

		witchesLink = func(domain, repo string) error {
			return expectedErr
		}

		err := linkCmd.RunE(linkCmd, []string{"users"})
		assert.ErrorIs(t, err, expectedErr)
	})

	t.Run("path error", func(t *testing.T) {
		linkRepo, linkPath = "", "./modules/users"
		expectedErr := errors.New("link path failed")

		witchesLinkPath = func(domain, path string) error {
			return expectedErr
		}

		err := linkCmd.RunE(linkCmd, []string{"users"})
		assert.ErrorIs(t, err, expectedErr)
	})
}
