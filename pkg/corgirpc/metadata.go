package corgirpc

// Metadata represents metadata for RPC calls
type Metadata struct {
	data map[string]string
}

// NewMetadata creates new metadata
func NewMetadata() *Metadata {
	return &Metadata{
		data: make(map[string]string),
	}
}

// Set sets a key-value pair in metadata
func (m *Metadata) Set(key, value string) {
	m.data[key] = value
}

// Get gets a value by key from metadata
func (m *Metadata) Get(key string) (string, bool) {
	value, ok := m.data[key]
	return value, ok
}

// Delete removes a key from metadata
func (m *Metadata) Delete(key string) {
	delete(m.data, key)
}

// GetAll returns all metadata as a map
func (m *Metadata) GetAll() map[string]string {
	result := make(map[string]string)
	for k, v := range m.data {
		result[k] = v
	}
	return result
}

// Clone creates a copy of the metadata
func (m *Metadata) Clone() *Metadata {
	clone := NewMetadata()
	for k, v := range m.data {
		clone.data[k] = v
	}
	return clone
}