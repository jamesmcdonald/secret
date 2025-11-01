package secret

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"strings"
)

type Secret struct {
	metadata map[string]string
	data     map[string]string
}

func New() *Secret {
	return &Secret{
		metadata: make(map[string]string),
		data:     make(map[string]string),
	}
}

func NewWithData(data map[string]string) *Secret {
	s := New()
	s.data = data
	return s
}

func NewWithDataAndMeta(data, metadata map[string]string) *Secret {
	s := New()
	s.data = data
	s.metadata = metadata
	return s
}

func (s *Secret) SetMetadata(key, value string) {
	s.metadata[key] = value
}

func (s *Secret) MetadataValue(key string) (string, bool) {
	value, ok := s.metadata[key]
	return value, ok
}

func (s *Secret) Metadata() map[string]string {
	copy := make(map[string]string)
	maps.Copy(copy, s.metadata)
	return copy
}

func (s *Secret) Data() map[string]string {
	copy := make(map[string]string)
	maps.Copy(copy, s.data)
	return copy
}

// Set method    adds a key-value pair to the secret. If the value starts
// with @, the rest is treated as a filename to read the value from.
func (s *Secret) Set(key, value string) error {
	if len(value) > 0 && value[0] == '@' {
		filename := value[1:]
		content, err := os.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("failed to read key %s from file %s: %w", key, value, err)
		}
		value = strings.TrimSpace(string(content))
	}
	s.data[key] = value
	return nil
}

// Patch method  metges a patch into the secret. The patch is a JSON object
// with key-value pairs.
func (s *Secret) Patch(patch string) error {
	var p map[string]string
	err := json.Unmarshal([]byte(patch), &p)
	if err != nil {
		return err
	}
	maps.Copy(s.data, p)
	return nil
}

func (s *Secret) Remove(key string) {
	delete(s.data, key)
}

// Replace method replaces the entire data of the secret with the provided map.
func (s *Secret) Replace(data map[string]string) {
	s.data = data
}

// Equals method compares two secrets for equality, based on their data only.
func (s *Secret) Equals(other *Secret) bool {
	return maps.Equal(s.data, other.data)
}

// Clone method returns a copy of the secret, with copies of both its data
// and metadata.
func (s *Secret) Clone() *Secret {
	clone := New()
	maps.Copy(clone.metadata, s.metadata)
	maps.Copy(clone.data, s.data)
	return clone
}

// Patches applies a list of patches to the secret
func (s *Secret) Patches(patches []string) error {
	for _, p := range patches {
		if err := s.Patch(p); err != nil {
			return err
		}
	}
	return nil
}

// Sets applies a list of sets provided in for the form "key=value" as a
// slice of stringg
func (s *Secret) Sets(args []string) error {
	for _, a := range args {
		parts := strings.SplitN(a, "=", 2)
		key, value := parts[0], parts[1]
		if len(key) == 0 || len(value) == 0 {
			return fmt.Errorf("invalid set argument: %q", a)
		}
		err := s.Set(key, value)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Secret) Removes(removes []string) {
	for _, r := range removes {
		s.Remove(r)
	}
}
