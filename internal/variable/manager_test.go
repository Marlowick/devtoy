package variable

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	if m == nil {
		t.Fatal("NewManager() returned nil")
	}
	if m.tempDir == "" {
		t.Error("tempDir is empty")
	}
	if m.persistentDir == "" {
		t.Error("persistentDir is empty")
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"with/slash", "with_slash"},
		{"with\\backslash", "with_backslash"},
		{"with..dots", "with__dots"},
		{"with\x00null", "withnull"},
	}
	
	for _, tt := range tests {
		result := sanitizeName(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeName(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestSetAndGet(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	// Test temporary variable
	name := "test_var"
	content := []byte("test content")
	
	err = m.Set(name, content, false)
	if err != nil {
		t.Fatalf("Set() failed: %v", err)
	}
	
	retrieved, err := m.Get(name)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	
	if string(retrieved) != string(content) {
		t.Errorf("Get() = %q, want %q", retrieved, content)
	}
	
	// Cleanup
	m.Delete(name)
}

func TestSetPersistent(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	name := "test_persistent"
	content := []byte("persistent content")
	
	err = m.Set(name, content, true)
	if err != nil {
		t.Fatalf("Set() with durable=true failed: %v", err)
	}
	
	// Verify directory was created
	if _, err := os.Stat(m.persistentDir); os.IsNotExist(err) {
		t.Error("Persistent directory was not created")
	}
	
	retrieved, err := m.Get(name)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	
	if string(retrieved) != string(content) {
		t.Errorf("Get() = %q, want %q", retrieved, content)
	}
	
	// Cleanup
	m.Delete(name)
}

func TestStorageMigration(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	name := "test_migration"
	tempContent := []byte("temporary")
	persistentContent := []byte("persistent")
	
	// Set as temporary
	err = m.Set(name, tempContent, false)
	if err != nil {
		t.Fatalf("Set() temporary failed: %v", err)
	}
	
	// Verify it's in temp storage
	tempPath := m.getStoragePath(name, Temporary)
	if _, err := os.Stat(tempPath); os.IsNotExist(err) {
		t.Error("Temporary variable was not created")
	}
	
	// Set as persistent (should migrate)
	err = m.Set(name, persistentContent, true)
	if err != nil {
		t.Fatalf("Set() persistent failed: %v", err)
	}
	
	// Verify temp is gone and persistent exists
	if _, err := os.Stat(tempPath); !os.IsNotExist(err) {
		t.Error("Temporary variable was not removed after migration")
	}
	
	persistentPath := m.getStoragePath(name, Persistent)
	if _, err := os.Stat(persistentPath); os.IsNotExist(err) {
		t.Error("Persistent variable was not created")
	}
	
	// Cleanup
	m.Delete(name)
}

func TestRecencyPriority(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	name := "test_recency"
	oldContent := []byte("old")
	newContent := []byte("new")
	
	// Create temporary variable
	err = m.Set(name, oldContent, false)
	if err != nil {
		t.Fatalf("Set() temporary failed: %v", err)
	}
	
	// Wait a bit to ensure different timestamps
	time.Sleep(10 * time.Millisecond)
	
	// Create persistent variable with same name (newer)
	persistentPath := m.getStoragePath(name, Persistent)
	os.MkdirAll(filepath.Dir(persistentPath), 0755)
	err = os.WriteFile(persistentPath, newContent, 0644)
	if err != nil {
		t.Fatalf("WriteFile() failed: %v", err)
	}
	
	// Get should return the newer one
	retrieved, err := m.Get(name)
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	
	if string(retrieved) != string(newContent) {
		t.Errorf("Get() = %q, want %q (should return most recent)", retrieved, newContent)
	}
	
	// Cleanup
	m.Delete(name)
}

func TestGetNonExistent(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	_, err = m.Get("nonexistent_variable")
	if err == nil {
		t.Error("Get() should return error for non-existent variable")
	}
}

func TestList(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	// Create some test variables
	m.Set("var1", []byte("content1"), false)
	m.Set("var2", []byte("content2"), true)
	
	variables, err := m.List()
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}
	
	// Should have at least our 2 variables
	found := 0
	for _, v := range variables {
		if v.Name == "var1" || v.Name == "var2" {
			found++
		}
	}
	
	if found < 2 {
		t.Errorf("List() found %d variables, want at least 2", found)
	}
	
	// Cleanup
	m.Delete("var1")
	m.Delete("var2")
}

func TestExists(t *testing.T) {
	m, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() failed: %v", err)
	}
	
	name := "test_exists"
	
	// Should not exist initially
	exists, _, err := m.Exists(name)
	if err != nil {
		t.Fatalf("Exists() failed: %v", err)
	}
	if exists {
		t.Error("Exists() returned true for non-existent variable")
	}
	
	// Create temporary variable
	m.Set(name, []byte("content"), false)
	
	exists, storageType, err := m.Exists(name)
	if err != nil {
		t.Fatalf("Exists() failed: %v", err)
	}
	if !exists {
		t.Error("Exists() returned false for existing variable")
	}
	if storageType != Temporary {
		t.Errorf("Exists() returned storage type %v, want Temporary", storageType)
	}
	
	// Cleanup
	m.Delete(name)
}
