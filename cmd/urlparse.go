package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/Marlowick/devflow/internal/urlparser"
	"github.com/spf13/cobra"
)

var urlparseCmd = &cobra.Command{
	Use:   "urlparse",
	Short: "Parse URLs from stdin and extract components",
	Long: `Parse URLs from stdin and extract components including scheme, host, path, 
query parameters, and fragment.

The output displays all URL components in a readable format, making it easy to
inspect and understand complex URLs with multiple query parameters.

This is useful for debugging API calls, analyzing web requests, or extracting
specific parts of URLs in scripts.

Examples:
  # Parse a simple URL
  echo "https://example.com/path" | devflow urlparse

  # Parse URL with query parameters
  echo "https://api.example.com/search?q=test&limit=10" | devflow urlparse

  # Parse URL from a file
  cat url.txt | devflow urlparse

  # Extract URL from curl verbose output
  curl -v https://example.com 2>&1 | grep "GET" | awk '{print $2}' | devflow urlparse`,
	RunE: runURLParse,
}

func init() {
	rootCmd.AddCommand(urlparseCmd)
}

func runURLParse(cmd *cobra.Command, args []string) error {
	// Read URL from stdin
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("failed to read from stdin: %w", err)
	}

	rawURL := string(input)
	// Trim whitespace and newlines
	rawURL = trimWhitespace(rawURL)

	if rawURL == "" {
		return fmt.Errorf("no URL provided in stdin")
	}

	// Create parser and parse URL
	parser := urlparser.NewParser()
	parsed, err := parser.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("failed to parse URL: %w", err)
	}

	// Format and output result
	output := parser.Format(parsed)
	fmt.Print(output)

	return nil
}

// trimWhitespace removes leading and trailing whitespace including newlines
func trimWhitespace(s string) string {
	start := 0
	end := len(s)

	// Trim leading whitespace
	for start < end && isWhitespace(s[start]) {
		start++
	}

	// Trim trailing whitespace
	for end > start && isWhitespace(s[end-1]) {
		end--
	}

	return s[start:end]
}

func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
