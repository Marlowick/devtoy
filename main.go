package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Marlowick/devflow/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		// Write error to stderr
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		
		// Determine exit code based on error type
		exitCode := getExitCode(err)
		os.Exit(exitCode)
	}
}

// getExitCode determines the appropriate exit code based on the error
func getExitCode(err error) int {
	errMsg := err.Error()
	
	// System errors (exit code 2)
	systemErrorKeywords := []string{
		"failed to initialize",
		"failed to create directory",
		"failed to write to stdout",
		"failed to read from stdin",
		"permission denied",
		"disk full",
		"no space left",
		"TUI execution failed",
	}
	
	for _, keyword := range systemErrorKeywords {
		if strings.Contains(strings.ToLower(errMsg), keyword) {
			return 2
		}
	}
	
	// User errors (exit code 1) - default
	return 1
}
