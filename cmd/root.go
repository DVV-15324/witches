package cmd

import (
	"github.com/spf13/cobra"
	"os"
)

var exitFunc = os.Exit

var executeRoot = func() error {
	return rootCmd.Execute()
}

var rootCmd = &cobra.Command{
	Use:     "witches",
	Version: "v1.1.2",
	Short:   "Witches CLI – A Go-based command-line tool for scaffolding and generating backend projects quickly and efficiently",
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func Execute() {
	err := executeRoot()
	if err != nil {
		exitFunc(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
	// Scaffold
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(removeCmd)
	rootCmd.AddCommand(linkCmd)
	linkCmd.Flags().StringVar(&linkRepo, "repo", "", "GitHub repository URL")
	linkCmd.Flags().StringVar(&linkPath, "path", "", "Local project path")
	linkCmd.MarkFlagsMutuallyExclusive("repo", "path")
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(migrateDropCmd)
	migrateCmd.AddCommand(migrateUpCmd)
	migrateCmd.AddCommand(migrateDownCmd)
	migrateCmd.AddCommand(migrateVersionCmd)
	migrateCmd.AddCommand(migrateForceCmd)
}
