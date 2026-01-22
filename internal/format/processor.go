package format

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// Format represents the type of format processing to apply
type Format string

const (
	FormatPlain Format = "plain"
	FormatJSON  Format = "json"
	FormatURL   Format = "url"
)

// FormatProcessor handles data transformation according to specified formats
type FormatProcessor interface {
	Process(content []byte, format Format) ([]byte, error)
	GetExtension(format Format) string
}

// DefaultProcessor is the default implementation of FormatProcessor
type DefaultProcessor struct{}

// NewProcessor creates a new FormatProcessor
func NewProcessor() FormatProcessor {
	return &DefaultProcessor{}
}

// Process transforms content according to the specified format
func (p *DefaultProcessor) Process(content []byte, format Format) ([]byte, error) {
	switch format {
	case FormatPlain:
		return p.processPlain(content)
	case FormatJSON:
		return p.processJSON(content)
	case FormatURL:
		return p.processURL(content)
	default:
		return p.processPlain(content)
	}
}

// GetExtension returns the appropriate file extension for the format
func (p *DefaultProcessor) GetExtension(format Format) string {
	switch format {
	case FormatJSON:
		return ".json"
	default:
		return ".txt"
	}
}

// processPlain returns content unchanged (identity function)
func (p *DefaultProcessor) processPlain(content []byte) ([]byte, error) {
	return content, nil
}

// processJSON parses and pretty-prints JSON content
func (p *DefaultProcessor) processJSON(content []byte) ([]byte, error) {
	var data interface{}
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	formatted, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to format JSON: %w", err)
	}

	return formatted, nil
}

// processURL parses URL and formats it as readable structure
func (p *DefaultProcessor) processURL(content []byte) ([]byte, error) {
	rawURL := strings.TrimSpace(string(content))
	
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	var result strings.Builder
	result.WriteString("URL Components:\n")
	result.WriteString(fmt.Sprintf("  Scheme: %s\n", parsedURL.Scheme))
	result.WriteString(fmt.Sprintf("  Host: %s\n", parsedURL.Host))
	result.WriteString(fmt.Sprintf("  Path: %s\n", parsedURL.Path))
	
	if parsedURL.RawQuery != "" {
		result.WriteString(fmt.Sprintf("  Raw Query: %s\n", parsedURL.RawQuery))
		result.WriteString("  Query Parameters:\n")
		
		queryParams := parsedURL.Query()
		for key, values := range queryParams {
			for _, value := range values {
				result.WriteString(fmt.Sprintf("    %s: %s\n", key, value))
			}
		}
	}
	
	if parsedURL.Fragment != "" {
		result.WriteString(fmt.Sprintf("  Fragment: %s\n", parsedURL.Fragment))
	}

	return []byte(result.String()), nil
}
