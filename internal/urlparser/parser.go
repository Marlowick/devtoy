package urlparser

import (
	"fmt"
	"net/url"
	"strings"
)

// URLParser defines the interface for parsing URLs
type URLParser interface {
	Parse(rawURL string) (*ParsedURL, error)
	Format(parsed *ParsedURL) string
}

// ParsedURL represents a parsed URL with all its components
type ParsedURL struct {
	Scheme      string
	Host        string
	Path        string
	RawQuery    string
	QueryParams map[string][]string
	Fragment    string
}

// Parser implements the URLParser interface
type Parser struct{}

// NewParser creates a new URL parser
func NewParser() URLParser {
	return &Parser{}
}

// Parse parses a raw URL string into its components
func (p *Parser) Parse(rawURL string) (*ParsedURL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	parsed := &ParsedURL{
		Scheme:      u.Scheme,
		Host:        u.Host,
		Path:        u.Path,
		RawQuery:    u.RawQuery,
		QueryParams: make(map[string][]string),
		Fragment:    u.Fragment,
	}

	// Parse query parameters
	if u.RawQuery != "" {
		parsed.QueryParams = u.Query()
	}

	return parsed, nil
}

// Format formats a ParsedURL into a readable structure
func (p *Parser) Format(parsed *ParsedURL) string {
	var sb strings.Builder

	sb.WriteString("URL Components:\n")
	sb.WriteString(fmt.Sprintf("  Scheme: %s\n", parsed.Scheme))
	sb.WriteString(fmt.Sprintf("  Host: %s\n", parsed.Host))
	sb.WriteString(fmt.Sprintf("  Path: %s\n", parsed.Path))

	if parsed.Fragment != "" {
		sb.WriteString(fmt.Sprintf("  Fragment: %s\n", parsed.Fragment))
	}

	if len(parsed.QueryParams) > 0 {
		sb.WriteString("\nQuery Parameters:\n")
		for key, values := range parsed.QueryParams {
			for _, value := range values {
				sb.WriteString(fmt.Sprintf("  %s: %s\n", key, value))
			}
		}
	}

	return sb.String()
}
