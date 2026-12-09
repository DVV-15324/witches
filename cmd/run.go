package cmd

import (
	"fmt"
	run "github.com/DVV-15324/witches/cmd/run"
	utils "github.com/DVV-15324/witches/cmd/utils"
	"github.com/spf13/cobra"
	"strings"
)

var (
	witchesCreate   = run.WitchesCreate
	witchesInit     = run.WitchesInit
	witchesRun      = run.WitchesRun
	witchesInstall  = run.WitchesInstall
	witchesAdd      = run.WitchesAdd
	witchesRemove   = run.WitchesRemove
	witchesLink     = run.WitchesLink
	witchesLinkPath = run.WitchesLinkPath
	loadConfig      = utils.Load
)

var (
	linkRepo string
	linkPath string
)

var createCmd = &cobra.Command{
	Use:   "create <project-name>",
	Short: "Creates a new Go project using the Witches project generator.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		witchesCreate(args[0])
	},
}

var initCmd = &cobra.Command{
	Use:   "init",
	Args:  cobra.NoArgs,
	Short: "Initializes the project by setting up the required configuration and database environment based on the selected database driver.",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := loadConfig()
		witchesInit(cfg.DBDriver)
	},
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Starts the Go application using the project's configured run process.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return witchesRun()
	},
}

var installCmd = &cobra.Command{
	Use:  "install",
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := loadConfig()
		witchesInstall(cfg.DBDriver)
	},
}

var addCmd = &cobra.Command{
	Use:   "add <domain-name>",
	Short: "Generates a new domain module inside the existing Go project, following the predefined project architecture.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := loadConfig()

		domainName := args[0]
		if err := witchesAdd(domainName, cfg.DBDriver); err != nil {
			return err
		}

		fmt.Println("Module created successfully!")
		return nil
	},
}
var removeCmd = &cobra.Command{
	Use:   "rm <domain-name>",
	Short: "Removes an existing domain module from the project.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return witchesRemove(args[0])
	},
}

var linkCmd = &cobra.Command{
	Use:   "link <domain> [source]",
	Short: "Links an existing domain module from either a GitHub repository or a local project directory into the current Go project.",
	Args:  cobra.RangeArgs(1, 2),

	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]

		if linkRepo != "" {
			return witchesLink(domainName, linkRepo)
		}

		if linkPath != "" {
			return witchesLinkPath(domainName, linkPath)
		}

		if len(args) == 2 {
			source := args[1]

			if strings.HasPrefix(source, "https://") ||
				strings.HasPrefix(source, "http://") {
				return witchesLink(domainName, source)
			}

			return witchesLinkPath(domainName, source)
		}

		return fmt.Errorf(
			"specify a GitHub URL or local path using --repo or --path",
		)
	},
}
