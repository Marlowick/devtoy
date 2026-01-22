package diff

import (
	"fmt"
	"os"
	"os/exec"
)

// DiffTool represents the type of diff tool to use
type DiffTool string

const (
	VSCode  DiffTool = "vscode"
	VimDiff DiffTool = "vimdiff"
)

// DiffExecutor handles invocation of external diff tools
type DiffExecutor interface {
	Execute(file1, file2 string, tool string) error
}

// executor is the default implementation of DiffExecutor
type executor struct{}

// NewExecutor creates a new DiffExecutor instance
func NewExecutor() DiffExecutor {
	return &executor{}
}

// Execute invokes the specified diff tool with the two files
func (e *executor) Execute(file1, file2 string, tool string) error {
	var cmd *exec.Cmd

	switch DiffTool(tool) {
	case VSCode:
		cmd = exec.Command("code", "--diff", file1, file2)
	case VimDiff:
		cmd = exec.Command("vimdiff", file1, file2)
	default:
		return fmt.Errorf("unknown diff tool: %s", tool)
	}

	// Check if the tool exists in PATH
	if _, err := exec.LookPath(cmd.Path); err != nil {
		return fmt.Errorf("diff tool '%s' not found in PATH: %w", tool, err)
	}

	// For interactive tools like vimdiff, connect to current terminal
	if DiffTool(tool) == VimDiff {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}

	// Execute the command and wait for it to complete
	// For interactive tools like vimdiff, ignore exit codes since the user controls when they exit
	err := cmd.Run()
	if err != nil {
		// Only return error if the command couldn't be started
		if _, ok := err.(*exec.ExitError); !ok {
			return fmt.Errorf("failed to execute diff tool '%s': %w", tool, err)
		}
		// ExitError means the tool ran but exited with non-zero status, which is normal for interactive tools
	}

	return nil
}
