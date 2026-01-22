package format

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlainFormat(t *testing.T) {
	processor := NewProcessor()
	content := []byte("Hello, World!")
	
	result, err := processor.Process(content, FormatPlain)
	if err != nil {
		t.Fatalf("Plain format should not error: %v", err)
	}
	
	if string(result) != string(content) {
		t.Errorf("Plain format should return content unchanged. Got %s, want %s", result, content)
	}
}

func TestJSONFormat(t *testing.T) {
	processor := NewProcessor()
	content := []byte(`{"name":"test","value":123}`)
	
	result, err := processor.Process(content, FormatJSON)
	if err != nil {
		t.Fatalf("Valid JSON should not error: %v", err)
	}
	
	// Verify it's valid JSON
	var data interface{}
	if err := json.Unmarshal(result, &data); err != nil {
		t.Errorf("Result should be valid JSON: %v", err)
	}
	
	// Verify it's pretty-printed (contains newlines)
	if !strings.Contains(string(result), "\n") {
		t.Error("JSON should be pretty-printed with newlines")
	}
}

func TestJSONFormatInvalid(t *testing.T) {
	processor := NewProcessor()
	content := []byte(`{invalid json}`)
	
	_, err := processor.Process(content, FormatJSON)
	if err == nil {
		t.Error("Invalid JSON should return an error")
	}
}

func TestURLFormat(t *testing.T) {
	processor := NewProcessor()
	content := []byte("https://example.com/path?key=value&foo=bar#section")
	
	result, err := processor.Process(content, FormatURL)
	if err != nil {
		t.Fatalf("Valid URL should not error: %v", err)
	}
	
	resultStr := string(result)
	
	// Verify components are present
	if !strings.Contains(resultStr, "Scheme: https") {
		t.Error("Result should contain scheme")
	}
	if !strings.Contains(resultStr, "Host: example.com") {
		t.Error("Result should contain host")
	}
	if !strings.Contains(resultStr, "Path: /path") {
		t.Error("Result should contain path")
	}
	if !strings.Contains(resultStr, "key: value") {
		t.Error("Result should contain query parameter key=value")
	}
	if !strings.Contains(resultStr, "Fragment: section") {
		t.Error("Result should contain fragment")
	}
}

func TestGetExtension(t *testing.T) {
	processor := NewProcessor()
	
	tests := []struct {
		format Format
		want   string
	}{
		{FormatJSON, ".json"},
		{FormatPlain, ".txt"},
		{FormatURL, ".txt"},
	}
	
	for _, tt := range tests {
		got := processor.GetExtension(tt.format)
		if got != tt.want {
			t.Errorf("GetExtension(%s) = %s, want %s", tt.format, got, tt.want)
		}
	}
}
