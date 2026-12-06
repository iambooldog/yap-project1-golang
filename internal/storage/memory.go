package storage

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type UserURL struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type MemoryStorage struct {
	mu       sync.RWMutex
	urls     map[string]string
	userURLs map[string][]UserURL
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		urls:     make(map[string]string),
		userURLs: make(map[string][]UserURL),
	}
}

func (s *MemoryStorage) Save(userID, originalURL, baseURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := s.generateUniqueID()
	if err != nil {
		return "", err
	}

	shortURL := baseURL + "/" + id
	s.urls[id] = originalURL
	s.userURLs[userID] = append(s.userURLs[userID], UserURL{
		ShortURL:    shortURL,
		OriginalURL: originalURL,
	})

	return shortURL, nil
}

func (s *MemoryStorage) GetByID(id string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.urls[id]
	return originalURL, ok
}

func (s *MemoryStorage) GetByUser(userID string) []UserURL {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := s.userURLs[userID]
	if len(list) == 0 {
		return nil
	}

	result := make([]UserURL, len(list))
	copy(result, list)
	return result
}

func (s *MemoryStorage) generateUniqueID() (string, error) {
	buf := make([]byte, 4)
	for {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		id := hex.EncodeToString(buf)
		if _, exists := s.urls[id]; !exists {
			return id, nil
		}
	}
}
