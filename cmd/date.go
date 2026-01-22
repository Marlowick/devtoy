package cmd

import (
	"fmt"

	"github.com/Marlowick/devflow/internal/timeformat"
	"github.com/spf13/cobra"
)

var (
	dateNow    bool
	dateUnix   int64
	dateFormat string
)

var dateCmd = &cobra.Command{
	Use:   "date",
	Short: "Display and convert timestamps",
	Long: `Display the current time or convert Unix timestamps to formatted strings.

Use -now to display the current time, or -unix to convert a specific timestamp.
The output format is: {timestamp}\t{time_str}

The format string uses strftime-style syntax:
  %Y - Year (e.g., 2024)
  %m - Month (01-12)
  %d - Day (01-31)
  %H - Hour (00-23)
  %M - Minute (00-59)
  %S - Second (00-59)

Default format: "%Y-%m-%d %H:%M:%S"

Examples:
  # Display current time with default format
  devflow date -now

  # Display current time with custom format
  devflow date -now -f "%Y/%m/%d %H:%M"

  # Convert Unix timestamp to readable format
  devflow date -unix 1609459200

  # Convert timestamp with custom format
  devflow date -unix 1609459200 -f "%Y-%m-%d"

  # Use in scripts to get current timestamp
  TIMESTAMP=$(devflow date -now | cut -f1)`,
	RunE: runDate,
}

func init() {
	rootCmd.AddCommand(dateCmd)
	dateCmd.Flags().BoolVar(&dateNow, "now", false, "Display the current timestamp and formatted time")
	dateCmd.Flags().Int64Var(&dateUnix, "unix", 0, "Convert Unix timestamp (seconds since epoch) to formatted time")
	dateCmd.Flags().StringVarP(&dateFormat, "f", "f", "%Y-%m-%d %H:%M:%S", "Time format string using strftime-style syntax (e.g., %Y-%m-%d %H:%M:%S)")
}

func runDate(cmd *cobra.Command, args []string) error {
	formatter := timeformat.NewFormatter()

	// Check if both flags are provided
	if dateNow && cmd.Flags().Changed("unix") {
		return fmt.Errorf("cannot use both -now and -unix flags together")
	}

	// Check if neither flag is provided
	if !dateNow && !cmd.Flags().Changed("unix") {
		return fmt.Errorf("must specify either -now or -unix flag\nUsage: devflow date [-now | -unix TIMESTAMP] [-f FORMAT]")
	}

	// Validate format string is not empty
	if dateFormat == "" {
		return fmt.Errorf("invalid format string: format cannot be empty")
	}

	var output string
	var err error

	if dateNow {
		// Format current time
		output = formatter.FormatNow(dateFormat)
	} else {
		// Format Unix timestamp
		output, err = formatter.FormatUnix(dateUnix, dateFormat)
		if err != nil {
			return fmt.Errorf("failed to format timestamp: %w", err)
		}
	}

	// Write output to stdout
	fmt.Println(output)
	return nil
}
