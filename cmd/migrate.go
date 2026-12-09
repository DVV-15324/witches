package cmd

import (
	"fmt"

	cmd_migrate "github.com/DVV-15324/witches/cmd/migrate"
	utils "github.com/DVV-15324/witches/cmd/utils"
	"github.com/spf13/cobra"
)

var (
	loadMigrateConfig = utils.Load
	getMigrationsPath = utils.GetMigrationsURL

	migrateUp      = cmd_migrate.WitchesMigrateUp
	migrateDown    = cmd_migrate.WitchesMigrateDown
	migrateDrop    = cmd_migrate.WitchesMigrateDrop
	migrateVersion = cmd_migrate.WitchesMigrateVersion
	migrateForce   = cmd_migrate.WitchesMigrateForce
)
var migrateCmd = &cobra.Command{
	Use: "migrate",
	Run: func(cmd *cobra.Command, args []string) {},
}

func getMigrateConfig(pathArg string) (*utils.Config, string, error) {
	cfg := loadMigrateConfig()

	switch cfg.Env {
	case "development", "test":
	case "production":
		return nil, "", fmt.Errorf(
			"migrate command is not allowed in production",
		)
	default:
		return nil, "", fmt.Errorf("invalid ENV: %s", cfg.Env)
	}

	migratePath := getMigrationsPath(pathArg)
	return cfg, migratePath, nil
}

var migrateUpCmd = &cobra.Command{
	Use:   "up [path]",
	Short: "Applies 1 pending database migrations.",
	RunE: func(cmd *cobra.Command, args []string) error {
		pathArg := ""
		if len(args) > 0 {
			pathArg = args[0] // Lấy args[0] thay vì args[1]
		}
		cfg, migratePath, err := getMigrateConfig(pathArg)
		if err != nil {
			return err
		}
		return migrateUp(cfg, migratePath)
	},
}

var migrateDownCmd = &cobra.Command{
	Use:   "down [path]",
	Short: "Rolls back 1 the most recent migration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		pathArg := ""
		if len(args) > 0 {
			pathArg = args[0]
		}
		cfg, migratePath, err := getMigrateConfig(pathArg)
		if err != nil {
			return err
		}
		return migrateDown(cfg, migratePath)
	},
}

var migrateDropCmd = &cobra.Command{
	Use:   "drop [path]",
	Short: "Drops the migration-managed database schema.",
	RunE: func(cmd *cobra.Command, args []string) error {
		pathArg := ""
		if len(args) > 0 {
			pathArg = args[0]
		}
		cfg, migratePath, err := getMigrateConfig(pathArg)
		if err != nil {
			return err
		}
		return migrateDrop(cfg, migratePath)
	},
}

var migrateVersionCmd = &cobra.Command{
	Use:   "version [path]",
	Short: "Displays the current migration version.",
	RunE: func(cmd *cobra.Command, args []string) error {
		pathArg := ""
		if len(args) > 0 {
			pathArg = args[0]
		}
		cfg, migratePath, err := getMigrateConfig(pathArg)
		if err != nil {
			return err
		}
		return migrateVersion(cfg, migratePath)
	},
}

var migrateForceCmd = &cobra.Command{
	Use:   "force <version> [path]",
	Short: "Forces the migration version to the specified value.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 1 {
			return fmt.Errorf("correct syntax: witches migrate force <version> [path]")
		}
		version := args[0] // args[0] version

		pathArg := ""
		if len(args) > 1 {
			pathArg = args[1] // args[1] path
		}

		cfg, migratePath, err := getMigrateConfig(pathArg)
		if err != nil {
			return err
		}
		return migrateForce(cfg, migratePath, version)
	},
}
