package cmd

import (
	"fmt"

	run "github.com/DVV-15324/witches/cmd/run"
	utils "github.com/DVV-15324/witches/cmd/utils"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:  "create",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run.WitchesCreate(args[0])
	},
}

var runCmd = &cobra.Command{
	Use:  "run",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := run.WitchesRun(); err != nil {
			return err
		}
		return nil
	},
}

var installCmd = &cobra.Command{
	Use:  "install",
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := utils.Load()

		run.WitchesInstall(cfg.DBDriver)
	},
}

var addCmd = &cobra.Command{
	Use:  "add",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := utils.Load()

		domainName := args[0]
		if err := run.WitchesAdd(domainName, cfg.DBDriver); err != nil {
			return err
		}
		fmt.Println("Module created successfully!")
		return nil
	},
}
var removeCmd = &cobra.Command{
	Use:  "rm",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := run.WitchesRemove(args[0]); err != nil {
			return err
		}
		return nil
	},
}
var linkCmd = &cobra.Command{
	Use:  "link",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		url := args[1]
		if err := run.WitchesLink(domainName, url); err != nil {
			return err
		}
		return nil
	},
}
