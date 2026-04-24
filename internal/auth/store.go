package auth

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Session struct {
	ID          string
	GitHubToken string
	CreatedAt   time.Time
}

type Store struct {
	mu          sync.RWMutex
	oauthStates map[string]time.Time
	sessions    map[string]Session
}

func NewStore() *Store {
	return &Store{
		oauthStates: make(map[string]time.Time),
		sessions:    make(map[string]Session),
	}
}

func (s *Store) NewOAuthState() (string, error) {
	value, err := randomHex(24)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauthStates[value] = time.Now().Add(10 * time.Minute)
	return value, nil
}

func (s *Store) ConsumeOAuthState(value string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiresAt, ok := s.oauthStates[value]
	delete(s.oauthStates, value)
	return ok && time.Now().Before(expiresAt)
}

func (s *Store) NewSession(githubToken string) (Session, error) {
	value, err := randomHex(24)
	if err != nil {
		return Session{}, err
	}

	session := Session{
		ID:          value,
		GitHubToken: githubToken,
		CreatedAt:   time.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
	return session, nil
}

func (s *Store) GetSession(id string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	return session, ok
}

func (s *Store) DeleteSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}

func randomHex(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
