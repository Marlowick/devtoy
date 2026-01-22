# DevFlow CLI

A command-line tool for variable management, data comparison, URL parsing, and time conversion utilities.

## Features

- **Variable Management**: Store and retrieve data temporarily or persistently
- **Data Comparison**: Compare variables using external diff tools (VSCode, vimdiff)
- **Format Processing**: Pretty-print JSON, parse URLs before comparison
- **Interactive TUI**: Browse variables with content preview
- **URL Parsing**: Extract and display URL components and query parameters
- **Time Operations**: Display and convert Unix timestamps

## Installation

### Prerequisites

- Go 1.21 or higher

### Build from Source

```bash
git clone https://github.com/Marlowick/devflow.git
cd devflow
go build -o devflow
```

### Install to PATH

```bash
# Move the binary to a directory in your PATH
sudo mv devflow /usr/local/bin/

# Or add to your local bin
mv devflow ~/bin/
```

## Usage

### Variable Management

DevFlow supports two types of variable storage:

- **Temporary Storage** (default): Variables stored in the system's temp directory, may be cleaned up by the OS
- **Persistent Storage** (--durable flag): Variables stored in `~/.devflow/variable/`, remain until explicitly deleted

#### Store a Variable

```bash
# Store temporary variable from command output
echo "Hello World" | devflow set greeting

# Store persistent variable from file
cat config.json | devflow set myconfig --durable

# Store API response
curl https://api.example.com/data | devflow set apidata --durable
```

#### Retrieve a Variable

```bash
# Display variable content
devflow get greeting

# Use in a pipeline
devflow get apidata | jq '.results'

# Save to a file
devflow get myconfig > config.json

# Use as input to another command
devflow get query | xargs curl
```

#### List All Variables

```bash
# List all variables in table format
devflow list

# Launch interactive TUI for browsing
devflow list -i
```

The interactive TUI displays:
- Left panel: Variable list with navigation
- Right panel: Content preview
- Controls: Arrow keys to navigate, 'q' to quit

### Data Comparison

Compare two stored variables using external diff tools.

```bash
# Compare two variables with default settings (VSCode)
devflow diff config1 config2

# Compare JSON variables with pretty-printing
devflow diff api_response1 api_response2 -f json

# Compare URLs with component extraction
devflow diff url1 url2 -f url

# Use vimdiff instead of VSCode
devflow diff data1 data2 -t vimdiff

# Combine format and tool options
devflow diff config_old config_new -f json -t vimdiff
```

#### Supported Formats

- `plain` (default): Raw content without processing
- `json`: Parse and pretty-print JSON before comparison
- `url`: Parse URL and extract components/query parameters

#### Supported Diff Tools

- `vscode` (default): Visual Studio Code diff viewer
- `vimdiff`: Vim diff mode

### URL Parsing

Parse URLs from stdin and extract components.

```bash
# Parse a simple URL
echo "https://example.com/path" | devflow urlparse

# Parse URL with query parameters
echo "https://api.example.com/search?q=test&limit=10" | devflow urlparse

# Parse URL from a file
cat url.txt | devflow urlparse

# Extract URL from curl verbose output
curl -v https://example.com 2>&1 | grep "GET" | awk '{print $2}' | devflow urlparse
```

Output includes:
- Scheme (http, https, etc.)
- Host
- Path
- Query parameters (parsed and displayed individually)
- Fragment

### Time Operations

Display current time or convert Unix timestamps.

```bash
# Display current time with default format
devflow date --now

# Display current time with custom format
devflow date --now -f "%Y/%m/%d %H:%M"

# Convert Unix timestamp to readable format
devflow date --unix 1609459200

# Convert timestamp with custom format
devflow date --unix 1609459200 -f "%Y-%m-%d"

# Use in scripts to get current timestamp
TIMESTAMP=$(devflow date --now | cut -f1)
```

#### Time Format Syntax

Use strftime-style format strings:
- `%Y` - Year (e.g., 2024)
- `%m` - Month (01-12)
- `%d` - Day (01-31)
- `%H` - Hour (00-23)
- `%M` - Minute (00-59)
- `%S` - Second (00-59)

Default format: `%Y-%m-%d %H:%M:%S`

Output format: `{timestamp}\t{time_str}`

## Examples

### Workflow: API Development

```bash
# Capture API response
curl https://api.example.com/users/1 | devflow set user1 --durable

# Capture another response
curl https://api.example.com/users/2 | devflow set user2 --durable

# Compare responses with JSON formatting
devflow diff user1 user2 -f json

# Extract specific data
devflow get user1 | jq '.email'
```

### Workflow: Configuration Management

```bash
# Store current config
cat ~/.config/app/config.json | devflow set config_current --durable

# Make changes to config...

# Store new config
cat ~/.config/app/config.json | devflow set config_new --durable

# Compare configurations
devflow diff config_current config_new -f json

# Restore if needed
devflow get config_current > ~/.config/app/config.json
```

### Workflow: URL Analysis

```bash
# Store URLs for comparison
echo "https://api.example.com/v1/search?q=test&limit=10" | devflow set url1
echo "https://api.example.com/v2/search?query=test&max=10" | devflow set url2

# Compare URL structures
devflow diff url1 url2 -f url

# Parse and inspect a URL
echo "https://example.com/path?key=value" | devflow urlparse
```

### Workflow: Data Pipeline

```bash
# Store intermediate results
curl https://api.example.com/data | devflow set raw_data

# Process and store
devflow get raw_data | jq '.items' | devflow set processed_data

# Further processing
devflow get processed_data | jq 'map(select(.active == true))' | devflow set active_items

# Review all stored data
devflow list -i
```

## Storage Locations

### Temporary Variables

Stored in: `{OS_TEMP}/devflow/`

- Linux/macOS: `/tmp/devflow/`
- Windows: `%TEMP%\devflow\`

These may be cleaned up by the operating system.

### Persistent Variables

Stored in: `~/.devflow/variable/`

These remain until explicitly deleted or the directory is removed.

### Storage Type Migration

When you set a variable with a different storage type than it currently has:
- The old variable is automatically removed
- The new variable is created in the specified location

```bash
# Create temporary variable
echo "data" | devflow set myvar

# Migrate to persistent storage
echo "data" | devflow set myvar --durable
```

## Error Handling

DevFlow provides clear error messages for common issues:

- **Variable not found**: Specifies which variable name was not found
- **Invalid format**: Details about JSON or URL parsing errors
- **Tool not available**: Informs which diff tool is missing
- **Filesystem errors**: Includes system error details

All errors are written to stderr and the command exits with a non-zero status code.

## Help and Documentation

```bash
# Display general help
devflow --help

# Display help for a specific command
devflow set --help
devflow get --help
devflow diff --help
devflow list --help
devflow urlparse --help
devflow date --help
```

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./internal/variable/
```

### Project Structure

```
devflow/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── set.go             # Set command
│   ├── get.go             # Get command
│   ├── diff.go            # Diff command
│   ├── list.go            # List command
│   ├── urlparse.go        # URL parse command
│   └── date.go            # Date command
├── internal/              # Internal packages
│   ├── variable/          # Variable management
│   ├── format/            # Format processing
│   ├── diff/              # Diff tool execution
│   ├── tui/               # Terminal UI
│   ├── urlparser/         # URL parsing
│   └── timeformat/        # Time formatting
└── main.go                # Entry point
```

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
