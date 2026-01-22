package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/Marlowick/devflow/internal/variable"
	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set [variable]",
	Short: "Store data from stdin to a named variable",
	Long: `Store data from stdin to a named variable.

Variables can be stored temporarily (default) or persistently with the --durable flag.
Temporary variables are stored in the system's temp directory and may be cleaned up.
Persistent variables are stored in ~/.devflow/variable/ and remain until explicitly deleted.

If a variable already exists, it will be overwritten. If the storage type changes
(temporary to persistent or vice versa), the old variable is removed and the new
one is created in the specified location.

Examples:
  # Store temporary variable from command output
  echo "Hello World" | devflow set greeting

  # Store persistent variable from file
  cat config.json | devflow set myconfig --durable

  # Store API response
  curl https://api.example.com/data | devflow set apidata --durable`,
	Args: cobra.ExactArgs(1),
	RunE: runSet,
}

var durableFlag bool

func init() {
	setCmd.Flags().BoolVar(&durableFlag, "durable", false, "Store variable persistently in ~/.devflow/variable/ (default: temporary storage)")
	rootCmd.AddCommand(setCmd)
}

func runSet(cmd *cobra.Command, args []string) error {
	variableName := args[0]
	
	// Read content from stdin
	content, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("failed to read from stdin: %w", err)
	}
	
	// Create variable manager
	manager, err := variable.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize variable manager: %w", err)
	}
	
	// Store the variable
	if err := manager.Set(variableName, content, durableFlag); err != nil {
		return fmt.Errorf("failed to set variable '%s': %w", variableName, err)
	}
	
	return nil
}
