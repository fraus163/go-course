package client

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"lab9/internal/model"
)

// SessionStorage handles persisting and retrieving session credentials.
type SessionStorage interface {
	Load() (*model.SessionInfo, error)
	Save(sess *model.SessionInfo) error
	Clear() error
}

// FileSessionStore saves sessions to a JSON file.
type FileSessionStore struct {
	filePath string
	mu       sync.Mutex
}

// NewFileSessionStore initializes a file-based session store.
func NewFileSessionStore(filename string) *FileSessionStore {
	if filename == "" {
		filename = ".session.json"
	}
	return &FileSessionStore{filePath: filename}
}

// Load reads and unmarshals the session from disk.
func (f *FileSessionStore) Load() (*model.SessionInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := os.ReadFile(f.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var sess model.SessionInfo
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, err
	}

	// If session has expired, treat it as non-existent
	if !sess.ExpiresAt.IsZero() && time.Now().After(sess.ExpiresAt) {
		_ = os.Remove(f.filePath)
		return nil, nil
	}

	return &sess, nil
}

// Save marshals and writes the session to disk.
func (f *FileSessionStore) Save(sess *model.SessionInfo) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if sess == nil {
		return errors.New("cannot save nil session")
	}

	dir := filepath.Dir(f.filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(f.filePath, data, 0600)
}

// Clear removes the session file from disk.
func (f *FileSessionStore) Clear() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if err := os.Remove(f.filePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// MemorySessionStore is an in-memory session store for tests or ephemeral runs.
type MemorySessionStore struct {
	mu   sync.RWMutex
	sess *model.SessionInfo
}

func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{}
}

func (m *MemorySessionStore) Load() (*model.SessionInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.sess == nil {
		return nil, nil
	}
	if !m.sess.ExpiresAt.IsZero() && time.Now().After(m.sess.ExpiresAt) {
		return nil, nil
	}
	copySess := *m.sess
	return &copySess, nil
}

func (m *MemorySessionStore) Save(sess *model.SessionInfo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sess == nil {
		m.sess = nil
		return nil
	}
	copySess := *sess
	m.sess = &copySess
	return nil
}

func (m *MemorySessionStore) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sess = nil
	return nil
}
