package cmd

import (
	"errors"
	"testing"

	"github.com/DVV-15324/witches/cmd/utils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupMigrateMocks(t *testing.T, env string) {
	t.Helper()

	oldLoad := loadMigrateConfig
	oldPath := getMigrationsPath
	oldUp := migrateUp
	oldDown := migrateDown
	oldDrop := migrateDrop
	oldVersion := migrateVersion
	oldForce := migrateForce

	loadMigrateConfig = func() *utils.Config {
		return &utils.Config{Env: env}
	}

	getMigrationsPath = func(path string) string {
		if path == "" {
			return "migrate/migrations"
		}
		return path
	}

	t.Cleanup(func() {
		loadMigrateConfig = oldLoad
		getMigrationsPath = oldPath
		migrateUp = oldUp
		migrateDown = oldDown
		migrateDrop = oldDrop
		migrateVersion = oldVersion
		migrateForce = oldForce
	})
}

func TestGetMigrateConfig(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		path     string
		wantPath string
		wantErr  string
	}{
		{
			name:     "development",
			env:      "development",
			path:     "custom/migrations",
			wantPath: "custom/migrations",
		},
		{
			name:     "test",
			env:      "test",
			path:     "test/migrations",
			wantPath: "test/migrations",
		},
		{
			name:     "default path",
			env:      "development",
			wantPath: "migrate/migrations",
		},
		{
			name:    "production",
			env:     "production",
			wantErr: "migrate command is not allowed in production",
		},
		{
			name:    "invalid environment",
			env:     "staging",
			wantErr: "invalid ENV: staging",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMigrateMocks(t, tt.env)

			cfg, path, err := getMigrateConfig(tt.path)

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				assert.Nil(t, cfg)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, cfg)
			assert.Equal(t, tt.env, cfg.Env)
			assert.Equal(t, tt.wantPath, path)
		})
	}
}

func TestMigrateUp(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		args    []string
		wantErr error
	}{
		{"default path", "development", []string{}, nil},
		{"custom path", "test", []string{"custom/migrations"}, nil},
		{"migration error", "development", []string{}, errors.New("up failed")},
		{"production", "production", []string{}, nil},
		{"invalid env", "staging", []string{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMigrateMocks(t, tt.env)

			called := false

			migrateUp = func(cfg *utils.Config, path string) error {
				called = true

				if len(tt.args) > 0 {
					assert.Equal(t, tt.args[0], path)
				} else {
					assert.Equal(t, "migrate/migrations", path)
				}

				return tt.wantErr
			}

			err := migrateUpCmd.RunE(migrateUpCmd, tt.args)

			if tt.env == "production" {
				require.EqualError(t, err, "migrate command is not allowed in production")
				assert.False(t, called)
				return
			}

			if tt.env == "staging" {
				require.EqualError(t, err, "invalid ENV: staging")
				assert.False(t, called)
				return
			}

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.True(t, called)
		})
	}
}

func TestMigrateDown(t *testing.T) {
	setupMigrateMocks(t, "development")

	called := false

	migrateDown = func(cfg *utils.Config, path string) error {
		called = true
		assert.Equal(t, "custom/migrations", path)
		return nil
	}

	err := migrateDownCmd.RunE(
		migrateDownCmd,
		[]string{"custom/migrations"},
	)

	require.NoError(t, err)
	assert.True(t, called)
}

func TestMigrateDown_Error(t *testing.T) {
	setupMigrateMocks(t, "development")

	expectedErr := errors.New("down failed")

	migrateDown = func(cfg *utils.Config, path string) error {
		return expectedErr
	}

	err := migrateDownCmd.RunE(migrateDownCmd, []string{})

	require.ErrorIs(t, err, expectedErr)
}

func TestMigrateDrop(t *testing.T) {
	setupMigrateMocks(t, "test")

	called := false

	migrateDrop = func(cfg *utils.Config, path string) error {
		called = true
		assert.Equal(t, "migrate/migrations", path)
		return nil
	}

	err := migrateDropCmd.RunE(migrateDropCmd, []string{})

	require.NoError(t, err)
	assert.True(t, called)
}

func TestMigrateDrop_Error(t *testing.T) {
	setupMigrateMocks(t, "development")

	expectedErr := errors.New("drop failed")

	migrateDrop = func(cfg *utils.Config, path string) error {
		return expectedErr
	}

	err := migrateDropCmd.RunE(migrateDropCmd, []string{})

	require.ErrorIs(t, err, expectedErr)
}

func TestMigrateVersion(t *testing.T) {
	setupMigrateMocks(t, "development")

	called := false

	migrateVersion = func(cfg *utils.Config, path string) error {
		called = true
		assert.Equal(t, "custom/path", path)
		return nil
	}

	err := migrateVersionCmd.RunE(
		migrateVersionCmd,
		[]string{"custom/path"},
	)

	require.NoError(t, err)
	assert.True(t, called)
}

func TestMigrateVersion_Error(t *testing.T) {
	setupMigrateMocks(t, "development")

	expectedErr := errors.New("version failed")

	migrateVersion = func(cfg *utils.Config, path string) error {
		return expectedErr
	}

	err := migrateVersionCmd.RunE(migrateVersionCmd, []string{})

	require.ErrorIs(t, err, expectedErr)
}

func TestMigrateForce(t *testing.T) {
	setupMigrateMocks(t, "development")

	called := false

	migrateForce = func(
		cfg *utils.Config,
		path string,
		version string,
	) error {
		called = true

		assert.Equal(t, "migrate/migrations", path)
		assert.Equal(t, "5", version)

		return nil
	}

	err := migrateForceCmd.RunE(
		migrateForceCmd,
		[]string{"5"},
	)

	require.NoError(t, err)
	assert.True(t, called)
}

func TestMigrateForce_CustomPath(t *testing.T) {
	setupMigrateMocks(t, "test")

	migrateForce = func(
		cfg *utils.Config,
		path string,
		version string,
	) error {
		assert.Equal(t, "custom/migrations", path)
		assert.Equal(t, "10", version)
		return nil
	}

	err := migrateForceCmd.RunE(
		migrateForceCmd,
		[]string{"10", "custom/migrations"},
	)

	require.NoError(t, err)
}

func TestMigrateForce_MissingVersion(t *testing.T) {
	err := migrateForceCmd.RunE(migrateForceCmd, []string{})

	require.EqualError(
		t,
		err,
		"correct syntax: witches migrate force <version> [path]",
	)
}

func TestMigrateForce_Error(t *testing.T) {
	setupMigrateMocks(t, "development")

	expectedErr := errors.New("force failed")

	migrateForce = func(
		cfg *utils.Config,
		path string,
		version string,
	) error {
		return expectedErr
	}

	err := migrateForceCmd.RunE(
		migrateForceCmd,
		[]string{"5"},
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestMigrateCommands_ConfigError(t *testing.T) {
	tests := []struct {
		name string
		cmd  *cobra.Command
		args []string
	}{
		{
			name: "up config error",
			cmd:  migrateUpCmd,
		},
		{
			name: "down config error",
			cmd:  migrateDownCmd,
		},
		{
			name: "drop config error",
			cmd:  migrateDropCmd,
		},
		{
			name: "version config error",
			cmd:  migrateVersionCmd,
		},
		{
			name: "force config error",
			cmd:  migrateForceCmd,
			args: []string{"5"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMigrateMocks(t, "production")

			err := tt.cmd.RunE(tt.cmd, tt.args)

			require.EqualError(
				t,
				err,
				"migrate command is not allowed in production",
			)
		})
	}
}

func TestMigrateCommands_Arguments(t *testing.T) {
	tests := []struct {
		name string
		cmd  *cobra.Command
		args []string
		want string
	}{
		{"up with path", migrateUpCmd, []string{"custom/up"}, "custom/up"},
		{"up without path", migrateUpCmd, nil, "migrate/migrations"},

		{"down with path", migrateDownCmd, []string{"custom/down"}, "custom/down"},
		{"down without path", migrateDownCmd, nil, "migrate/migrations"},

		{"drop with path", migrateDropCmd, []string{"custom/drop"}, "custom/drop"},
		{"drop without path", migrateDropCmd, nil, "migrate/migrations"},

		{"version with path", migrateVersionCmd, []string{"custom/version"}, "custom/version"},
		{"version without path", migrateVersionCmd, nil, "migrate/migrations"},

		{"force with path", migrateForceCmd, []string{"10", "custom/force"}, "custom/force"},
		{"force without path", migrateForceCmd, []string{"10"}, "migrate/migrations"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMigrateMocks(t, "development")

			checkPath := func(path string) {
				assert.Equal(t, tt.want, path)
			}

			switch tt.cmd {
			case migrateUpCmd:
				migrateUp = func(cfg *utils.Config, path string) error {
					checkPath(path)
					return nil
				}
			case migrateDownCmd:
				migrateDown = func(cfg *utils.Config, path string) error {
					checkPath(path)
					return nil
				}
			case migrateDropCmd:
				migrateDrop = func(cfg *utils.Config, path string) error {
					checkPath(path)
					return nil
				}
			case migrateVersionCmd:
				migrateVersion = func(cfg *utils.Config, path string) error {
					checkPath(path)
					return nil
				}
			case migrateForceCmd:
				migrateForce = func(cfg *utils.Config, path, version string) error {
					checkPath(path)
					assert.Equal(t, "10", version)
					return nil
				}
			}

			err := tt.cmd.RunE(tt.cmd, tt.args)
			require.NoError(t, err)
		})
	}
}
func TestMigrateCommand_Run(t *testing.T) {
	require.NotNil(t, migrateCmd)
	require.NotNil(t, migrateCmd.Run)

	assert.NotPanics(t, func() {
		migrateCmd.Run(migrateCmd, []string{})
	})

	assert.NotPanics(t, func() {
		migrateCmd.Run(migrateCmd, []string{"up"})
	})
}
