package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/Marlowick/devflow/internal/diff"
	"github.com/Marlowick/devflow/internal/format"
	"github.com/Marlowick/devflow/internal/variable"
)

var (
	diffFormat string
	diffTool   string
)

var diffCmd = &cobra.Command{
	Use:   "diff [variable1] [variable2]",
	Short: "Compare two variables using external diff tools",
	Long: `Compare two stored variables using external diff tools like VSCode or vimdiff.

The content can be formatted before comparison to make differences more readable:
  - json: Parse and pretty-print JSON before comparison
  - url: Parse URL and extract components/query parameters
  - plain: Use raw content without processing (default)

The diff tool opens in a separate window and the command waits for it to complete.
Both variables must exist or the command will fail with an error.

Supported diff tools:
  - vscode: Visual Studio Code diff viewer (default)
  - vimdiff: Vim diff mode

Examples:
  # Compare two variables with default settings
  devflow diff config1 config2

  # Compare JSON variables with pretty-printing
  devflow diff api_response1 api_response2 -f json

  # Compare URLs with component extraction
  devflow diff url1 url2 -f url

  # Use vimdiff instead of VSCode
  devflow diff data1 data2 -t vimdiff

  # Compare formatted JSON with vimdiff
  devflow diff config_old config_new -f json -t vimdiff`,
	Args: cobra.ExactArgs(2),
	RunE: runDiff,
}

func init() {
	diffCmd.Flags().StringVarP(&diffFormat, "format", "f", "plain", "Format to apply before diff: json (pretty-print), url (parse components), plain (raw)")
	diffCmd.Flags().StringVarP(&diffTool, "tool", "t", "vscode", "Diff tool to use: vscode (Visual Studio Code), vimdiff (Vim)")
	rootCmd.AddCommand(diffCmd)
}

func runDiff(cmd *cobra.Command, args []string) error {
	variable1 := args[0]
	variable2 := args[1]

	// Create variable manager
	varManager, err := variable.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize variable manager: %w", err)
	}

	// Retrieve both variables
	content1, err := varManager.Get(variable1)
	if err != nil {
		return fmt.Errorf("failed to retrieve variable %s: %w", variable1, err)
	}

	content2, err := varManager.Get(variable2)
	if err != nil {
		return fmt.Errorf("failed to retrieve variable %s: %w", variable2, err)
	}

	// Process content with FormatProcessor
	processor := format.NewProcessor()
	formatType := format.Format(diffFormat)

	processedContent1, err := processor.Process(content1, formatType)
	if err != nil {
		return fmt.Errorf("failed to process %s: %w", variable1, err)
	}

	processedContent2, err := processor.Process(content2, formatType)
	if err != nil {
		return fmt.Errorf("failed to process %s: %w", variable2, err)
	}

	// Create temporary files with correct extensions
	extension := processor.GetExtension(formatType)
	tempDir := os.TempDir()

	tempFile1 := filepath.Join(tempDir, fmt.Sprintf("devflow_diff_%s%s", variable1, extension))
	tempFile2 := filepath.Join(tempDir, fmt.Sprintf("devflow_diff_%s%s", variable2, extension))

	// Write processed content to temporary files
	if err := os.WriteFile(tempFile1, processedContent1, 0644); err != nil {
		return fmt.Errorf("failed to create temporary file for %s: %w", variable1, err)
	}
	defer os.Remove(tempFile1)

	if err := os.WriteFile(tempFile2, processedContent2, 0644); err != nil {
		return fmt.Errorf("failed to create temporary file for %s: %w", variable2, err)
	}
	defer os.Remove(tempFile2)

	// Invoke diff tool
	executor := diff.NewExecutor()
	if err := executor.Execute(tempFile1, tempFile2, diffTool); err != nil {
		return fmt.Errorf("diff operation failed: %w", err)
	}

	return nil
}
