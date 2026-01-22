package cmd

import (
	"fmt"

	"github.com/Marlowick/devflow/internal/tui"
	"github.com/Marlowick/devflow/internal/variable"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all stored variables",
	Long: `List all stored variables from both temporary and persistent storage.

In non-interactive mode, displays a table with variable names and storage types.
In interactive mode (-i flag), launches a TUI with a variable list on the left
and content preview on the right.

The interactive TUI supports:
  - Arrow keys: Navigate through variables
  - q: Quit the TUI

Examples:
  # List all variables in table format
  devflow list

  # Launch interactive TUI for browsing
  devflow list -i

  # Count stored variables
  devflow list | wc -l`,
	RunE: runList,
}

var interactiveFlag bool

func init() {
	listCmd.Flags().BoolVarP(&interactiveFlag, "interactive", "i", false, "Launch interactive TUI with variable list and content preview")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	// Create variable manager
	manager, err := variable.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize variable manager: %w", err)
	}
	
	// Get list of variables
	variables, err := manager.List()
	if err != nil {
		return fmt.Errorf("failed to list variables: %w", err)
	}
	
	// Launch TUI if interactive flag is set
	if interactiveFlag {
		if err := tui.Run(variables, manager); err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}
		return nil
	}
	
	// Display variables in non-interactive mode
	if len(variables) == 0 {
		fmt.Println("No variables stored")
		return nil
	}
	
	// Format output clearly with variable name and storage type
	fmt.Printf("%-30s %s\n", "VARIABLE", "STORAGE")
	fmt.Printf("%-30s %s\n", "--------", "-------")
	for _, v := range variables {
		fmt.Printf("%-30s %s\n", v.Name, v.StorageType)
	}
	
	return nil
}
