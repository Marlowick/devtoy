package variable

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StorageType represents where a variable is stored
type StorageType int

const (
	Temporary StorageType = iota
	Persistent
)

func (s StorageType) String() string {
	switch s {
	case Temporary:
		return "temporary"
	case Persistent:
		return "persistent"
	default:
		return "unknown"
	}
}

// Variable represents a stored variable with metadata
type Variable struct {
	Name        string
	StorageType StorageType
	Path        string
	Size        int64
	ModTime     time.Time
}

// VariableManager handles variable storage and retrieval operations
type VariableManager interface {
	Set(name string, content []byte, durable bool) error
	Get(name string) ([]byte, error)
	List() ([]Variable, error)
	Delete(name string) error
	Exists(name string) (bool, StorageType, error)
}

// Manager implements VariableManager
type Manager struct {
	tempDir       string
	persistentDir string
}

// NewManager creates a new variable manager
func NewManager() (*Manager, error) {
	tempDir := filepath.Join(os.TempDir(), "devflow")
	
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}
	persistentDir := filepath.Join(homeDir, ".devflow", "variable")
	
	return &Manager{
		tempDir:       tempDir,
		persistentDir: persistentDir,
	}, nil
}

// sanitizeName sanitizes variable names to prevent directory traversal
func sanitizeName(name string) string {
	// Remove or replace dangerous characters
	// Replace ".." first before other replacements
	name = strings.ReplaceAll(name, "..", "__")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "\x00", "")
	
	// Limit length to 255 characters
	if len(name) > 255 {
		name = name[:255]
	}
	
	return name
}

// getStoragePath returns the full path for a variable in the specified storage type
func (m *Manager) getStoragePath(name string, storageType StorageType) string {
	sanitized := sanitizeName(name)
	if storageType == Persistent {
		return filepath.Join(m.persistentDir, sanitized)
	}
	return filepath.Join(m.tempDir, sanitized)
}

// Set stores a variable with the given name and content
func (m *Manager) Set(name string, content []byte, durable bool) error {
	storageType := Temporary
	if durable {
		storageType = Persistent
	}
	
	targetPath := m.getStoragePath(name, storageType)
	targetDir := filepath.Dir(targetPath)
	
	// Create directory if it doesn't exist
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", targetDir, err)
	}
	
	// Check if variable exists in the other storage location and remove it
	otherStorageType := Persistent
	if durable {
		otherStorageType = Temporary
	}
	otherPath := m.getStoragePath(name, otherStorageType)
	if _, err := os.Stat(otherPath); err == nil {
		if err := os.Remove(otherPath); err != nil {
			return fmt.Errorf("failed to remove old variable from %s storage: %w", otherStorageType, err)
		}
	}
	
	// Write the content to the target path
	if err := os.WriteFile(targetPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write variable %s: %w", name, err)
	}
	
	return nil
}

// Get retrieves a variable by name
func (m *Manager) Get(name string) ([]byte, error) {
	// Check both storage locations
	tempPath := m.getStoragePath(name, Temporary)
	persistentPath := m.getStoragePath(name, Persistent)
	
	tempInfo, tempErr := os.Stat(tempPath)
	persistentInfo, persistentErr := os.Stat(persistentPath)
	
	// If neither exists, return error
	if tempErr != nil && persistentErr != nil {
		return nil, fmt.Errorf("variable %s not found", name)
	}
	
	// Determine which file to read based on existence and recency
	var pathToRead string
	if tempErr == nil && persistentErr == nil {
		// Both exist, use most recently modified
		if tempInfo.ModTime().After(persistentInfo.ModTime()) {
			pathToRead = tempPath
		} else {
			pathToRead = persistentPath
		}
	} else if tempErr == nil {
		pathToRead = tempPath
	} else {
		pathToRead = persistentPath
	}
	
	content, err := os.ReadFile(pathToRead)
	if err != nil {
		return nil, fmt.Errorf("failed to read variable %s: %w", name, err)
	}
	
	return content, nil
}

// List returns all stored variables from both storage locations
func (m *Manager) List() ([]Variable, error) {
	var variables []Variable
	seen := make(map[string]bool)
	
	// List temporary variables
	if entries, err := os.ReadDir(m.tempDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				info, err := entry.Info()
				if err != nil {
					continue
				}
				variables = append(variables, Variable{
					Name:        entry.Name(),
					StorageType: Temporary,
					Path:        filepath.Join(m.tempDir, entry.Name()),
					Size:        info.Size(),
					ModTime:     info.ModTime(),
				})
				seen[entry.Name()] = true
			}
		}
	}
	
	// List persistent variables
	if entries, err := os.ReadDir(m.persistentDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				info, err := entry.Info()
				if err != nil {
					continue
				}
				variables = append(variables, Variable{
					Name:        entry.Name(),
					StorageType: Persistent,
					Path:        filepath.Join(m.persistentDir, entry.Name()),
					Size:        info.Size(),
					ModTime:     info.ModTime(),
				})
				seen[entry.Name()] = true
			}
		}
	}
	
	return variables, nil
}

// Delete removes a variable from storage
func (m *Manager) Delete(name string) error {
	tempPath := m.getStoragePath(name, Temporary)
	persistentPath := m.getStoragePath(name, Persistent)
	
	tempErr := os.Remove(tempPath)
	persistentErr := os.Remove(persistentPath)
	
	// If both fail, return error
	if tempErr != nil && persistentErr != nil {
		return fmt.Errorf("variable %s not found", name)
	}
	
	return nil
}

// Exists checks if a variable exists and returns its storage type
func (m *Manager) Exists(name string) (bool, StorageType, error) {
	tempPath := m.getStoragePath(name, Temporary)
	persistentPath := m.getStoragePath(name, Persistent)
	
	tempInfo, tempErr := os.Stat(tempPath)
	persistentInfo, persistentErr := os.Stat(persistentPath)
	
	// If neither exists
	if tempErr != nil && persistentErr != nil {
		return false, Temporary, nil
	}
	
	// If both exist, return the most recent one
	if tempErr == nil && persistentErr == nil {
		if tempInfo.ModTime().After(persistentInfo.ModTime()) {
			return true, Temporary, nil
		}
		return true, Persistent, nil
	}
	
	// Only one exists
	if tempErr == nil {
		return true, Temporary, nil
	}
	return true, Persistent, nil
}
