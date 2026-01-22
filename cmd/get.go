package cmd

import (
	"fmt"
	"os"

	"github.com/Marlowick/devflow/internal/variable"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [variable]",
	Short: "Retrieve a stored variable and output to stdout",
	Long: `Retrieve a stored variable and output its content to stdout.

The command searches for the variable in both temporary and persistent storage.
If the variable exists in both locations, the most recently modified one is returned.
This allows you to use variables in pipelines and scripts.

The command will exit with a non-zero status if the variable is not found.

Examples:
  # Retrieve and display a variable
  devflow get greeting

  # Use variable in a pipeline
  devflow get apidata | jq '.results'

  # Save variable to a file
  devflow get myconfig > config.json

  # Use variable as input to another command
  devflow get query | xargs curl`,
	Args: cobra.ExactArgs(1),
	RunE: runGet,
}

func init() {
	rootCmd.AddCommand(getCmd)
}

func runGet(cmd *cobra.Command, args []string) error {
	variableName := args[0]
	
	// Create variable manager
	manager, err := variable.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize variable manager: %w", err)
	}
	
	// Retrieve the variable
	content, err := manager.Get(variableName)
	if err != nil {
		return fmt.Errorf("failed to get variable '%s': %w", variableName, err)
	}
	
	// Write content to stdout
	if _, err := os.Stdout.Write(content); err != nil {
		return fmt.Errorf("failed to write to stdout: %w", err)
	}
	
	return nil
}
