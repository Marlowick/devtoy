package variable

import (
	"os"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: devflow-cli, Property 1: Set-Get Round Trip
// Validates: Requirements 1.1, 1.2, 2.2
func TestProperty_SetGetRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("set then get returns same content", prop.ForAll(
		func(name string, content []byte) bool {
			// Create a new manager for each test
			m, err := NewManager()
			if err != nil {
				t.Logf("NewManager() failed: %v", err)
				return false
			}

			// Test with temporary storage (durable=false)
			err = m.Set(name, content, false)
			if err != nil {
				t.Logf("Set() failed: %v", err)
				return false
			}

			retrieved, err := m.Get(name)
			if err != nil {
				t.Logf("Get() failed: %v", err)
				return false
			}

			// Cleanup
			m.Delete(name)

			// Verify content matches
			if len(retrieved) != len(content) {
				return false
			}
			for i := range content {
				if retrieved[i] != content[i] {
					return false
				}
			}

			return true
		},
		// Generate alphanumeric strings for variable names
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 100
		}),
		// Generate byte slices for content
		gen.SliceOf(gen.UInt8()),
	))

	properties.Property("set then get returns same content (persistent)", prop.ForAll(
		func(name string, content []byte) bool {
			// Create a new manager for each test
			m, err := NewManager()
			if err != nil {
				t.Logf("NewManager() failed: %v", err)
				return false
			}

			// Test with persistent storage (durable=true)
			err = m.Set(name, content, true)
			if err != nil {
				t.Logf("Set() with durable=true failed: %v", err)
				return false
			}

			retrieved, err := m.Get(name)
			if err != nil {
				t.Logf("Get() failed: %v", err)
				return false
			}

			// Cleanup
			m.Delete(name)

			// Verify content matches
			if len(retrieved) != len(content) {
				return false
			}
			for i := range content {
				if retrieved[i] != content[i] {
					return false
				}
			}

			return true
		},
		// Generate alphanumeric strings for variable names
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 100
		}),
		// Generate byte slices for content
		gen.SliceOf(gen.UInt8()),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: devflow-cli, Property 2: Storage Location Correctness
// Validates: Requirements 1.1, 1.2
func TestProperty_StorageLocationCorrectness(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("temporary storage creates file in temp directory", prop.ForAll(
		func(name string, content []byte) bool {
			// Create a new manager for each test
			m, err := NewManager()
			if err != nil {
				t.Logf("NewManager() failed: %v", err)
				return false
			}

			// Set with durable=false (temporary storage)
			err = m.Set(name, content, false)
			if err != nil {
				t.Logf("Set() with durable=false failed: %v", err)
				return false
			}

			// Get the storage paths
			tempPath := m.getStoragePath(name, Temporary)
			persistentPath := m.getStoragePath(name, Persistent)

			// Verify file exists in temp directory
			if _, err := os.Stat(tempPath); os.IsNotExist(err) {
				t.Logf("File does not exist in temp directory: %s", tempPath)
				m.Delete(name)
				return false
			}

			// Verify file does NOT exist in persistent directory
			if _, err := os.Stat(persistentPath); err == nil {
				t.Logf("File incorrectly exists in persistent directory: %s", persistentPath)
				m.Delete(name)
				return false
			}

			// Cleanup
			m.Delete(name)

			return true
		},
		// Generate alphanumeric strings for variable names
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 100
		}),
		// Generate byte slices for content
		gen.SliceOf(gen.UInt8()),
	))

	properties.Property("persistent storage creates file in ~/.devflow/variable/", prop.ForAll(
		func(name string, content []byte) bool {
			// Create a new manager for each test
			m, err := NewManager()
			if err != nil {
				t.Logf("NewManager() failed: %v", err)
				return false
			}

			// Set with durable=true (persistent storage)
			err = m.Set(name, content, true)
			if err != nil {
				t.Logf("Set() with durable=true failed: %v", err)
				return false
			}

			// Get the storage paths
			tempPath := m.getStoragePath(name, Temporary)
			persistentPath := m.getStoragePath(name, Persistent)

			// Verify file exists in persistent directory
			if _, err := os.Stat(persistentPath); os.IsNotExist(err) {
				t.Logf("File does not exist in persistent directory: %s", persistentPath)
				m.Delete(name)
				return false
			}

			// Verify file does NOT exist in temp directory
			if _, err := os.Stat(tempPath); err == nil {
				t.Logf("File incorrectly exists in temp directory: %s", tempPath)
				m.Delete(name)
				return false
			}

			// Cleanup
			m.Delete(name)

			return true
		},
		// Generate alphanumeric strings for variable names
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 100
		}),
		// Generate byte slices for content
		gen.SliceOf(gen.UInt8()),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
