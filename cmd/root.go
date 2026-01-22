package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devflow",
	Short: "A CLI tool for variable management and utilities",
	Long: `DevFlow is a command-line tool that provides variable management, 
data comparison, URL parsing, and time conversion utilities.

It allows you to store variables temporarily or persistently, compare data 
using external diff tools, parse URLs, and handle time operations.

Available Commands:
  set       Store data from stdin to a named variable
  get       Retrieve a stored variable and output to stdout
  diff      Compare two variables using external diff tools
  list      List all stored variables
  urlparse  Parse URLs from stdin and extract components
  date      Display and convert timestamps

Use "devflow [command] --help" for more information about a command.`,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Subcommands will be added here in subsequent tasks
}
