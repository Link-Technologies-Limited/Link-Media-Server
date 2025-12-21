package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	usersFile    = "users.json"
	sessionsFile = "sessions.json"
)

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"password_hash"`
	Email        string    `json:"email"`
	CreatedAt    time.Time `json:"created_at"`
	Preferences  UserPrefs `json:"preferences"`
	Libraries    []Library `json:"libraries"`
	Playlists    []Playlist `json:"playlists"`
}

type UserPrefs struct {
	DarkMode     bool   `json:"dark_mode"`
	DefaultView  string `json:"default_view"` // "grid" or "list"
	Volume       int    `json:"volume"`
	Visualizer   string `json:"visualizer"` // "bars", "wave", "circle", "particles"
}

type Library struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"` // "music" or "pictures"
	Path     string `json:"path"` // relative path in the location
	Location string `json:"location"` // "music" or "pictures"
}

type Playlist struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Items     []string `json:"items"` // array of file paths
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Session struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	IP        string    `json:"ip"`
}

type UserStore struct {
	mu       sync.RWMutex
	users    map[string]*User // keyed by user ID
	userByUsername map[string]*User
	sessions map[string]*Session // keyed by token
}

var userStore = newUserStore()

func newUserStore() *UserStore {
	store := &UserStore{
		users:    make(map[string]*User),
		userByUsername: make(map[string]*User),
		sessions: make(map[string]*Session),
	}

	if err := store.loadUsers(); err != nil && !os.IsNotExist(err) {
		fmt.Printf("Warning: failed to load users: %v\n", err)
	}

	if err := store.loadSessions(); err != nil && !os.IsNotExist(err) {
		fmt.Printf("Warning: failed to load sessions: %v\n", err)
	}

	// Clean expired sessions on startup
	store.cleanExpiredSessions()

	return store
}

func (s *UserStore) loadUsers() error {
	data, err := os.ReadFile(usersFile)
	if err != nil {
		return err
	}

	var users []*User
	if err := json.Unmarshal(data, &users); err != nil {
		return err
	}

	for _, user := range users {
		s.users[user.ID] = user
		s.userByUsername[user.Username] = user
	}

	return nil
}

func (s *UserStore) saveUsers() error {
	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(usersFile, data, 0600)
}

func (s *UserStore) loadSessions() error {
	data, err := os.ReadFile(sessionsFile)
	if err != nil {
		return err
	}

	var sessions []*Session
	if err := json.Unmarshal(data, &sessions); err != nil {
		return err
	}

	for _, session := range sessions {
		if time.Now().Before(session.ExpiresAt) {
			s.sessions[session.Token] = session
		}
	}

	return nil
}

func (s *UserStore) saveSessions() error {
	sessions := make([]*Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}

	data, err := json.MarshalIndent(sessions, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(sessionsFile, data, 0600)
}

func (s *UserStore) Register(username, password, email string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.userByUsername[username]; exists {
		return nil, fmt.Errorf("username already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		ID:           generateID(),
		Username:     username,
		PasswordHash: string(hash),
		Email:        email,
		CreatedAt:    time.Now(),
		Preferences: UserPrefs{
			DarkMode:    false,
			DefaultView: "grid",
			Volume:      80,
			Visualizer:  "bars",
		},
		Libraries:  []Library{},
		Playlists:  []Playlist{},
	}

	s.users[user.ID] = user
	s.userByUsername[username] = user

	if err := s.saveUsers(); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserStore) Login(username, password, ip string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.userByUsername[username]
	if !exists {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	token := generateToken()
	session := &Session{
		Token:     token,
		UserID:    user.ID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
		IP:        ip,
	}

	s.sessions[token] = session

	if err := s.saveSessions(); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *UserStore) Logout(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, token)
	return s.saveSessions()
}

func (s *UserStore) ValidateSession(token string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, exists := s.sessions[token]
	if !exists {
		return nil, fmt.Errorf("invalid session")
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, fmt.Errorf("session expired")
	}

	user, exists := s.users[session.UserID]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *UserStore) GetUser(userID string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[userID]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *UserStore) UpdatePreferences(userID string, prefs UserPrefs) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	user.Preferences = prefs
	return s.saveUsers()
}

func (s *UserStore) AddLibrary(userID string, lib Library) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	lib.ID = generateID()
	user.Libraries = append(user.Libraries, lib)
	return s.saveUsers()
}

func (s *UserStore) RemoveLibrary(userID, libraryID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	for i, lib := range user.Libraries {
		if lib.ID == libraryID {
			user.Libraries = append(user.Libraries[:i], user.Libraries[i+1:]...)
			return s.saveUsers()
		}
	}

	return fmt.Errorf("library not found")
}

func (s *UserStore) CreatePlaylist(userID, name string) (*Playlist, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	playlist := Playlist{
		ID:        generateID(),
		Name:      name,
		Items:     []string{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	user.Playlists = append(user.Playlists, playlist)

	if err := s.saveUsers(); err != nil {
		return nil, err
	}

	return &playlist, nil
}

func (s *UserStore) UpdatePlaylist(userID, playlistID string, items []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	for i := range user.Playlists {
		if user.Playlists[i].ID == playlistID {
			user.Playlists[i].Items = items
			user.Playlists[i].UpdatedAt = time.Now()
			return s.saveUsers()
		}
	}

	return fmt.Errorf("playlist not found")
}

func (s *UserStore) DeletePlaylist(userID, playlistID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return fmt.Errorf("user not found")
	}

	for i, playlist := range user.Playlists {
		if playlist.ID == playlistID {
			user.Playlists = append(user.Playlists[:i], user.Playlists[i+1:]...)
			return s.saveUsers()
		}
	}

	return fmt.Errorf("playlist not found")
}

func (s *UserStore) cleanExpiredSessions() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for token, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, token)
		}
	}

	s.saveSessions()
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// GetActiveSessions returns a map of active usernames to their last seen time
func (s *UserStore) GetActiveSessions() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]string)
	now := time.Now()

	for _, session := range s.sessions {
		if session.ExpiresAt.After(now) {
			user, exists := s.users[session.UserID]
			if exists {
				lastSeen := formatDuration(now.Sub(session.CreatedAt))
				result[user.Username] = lastSeen
			}
		}
	}

	return result
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	} else if d < time.Hour {
		minutes := int(d.Minutes())
		return fmt.Sprintf("%d min ago", minutes)
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		return fmt.Sprintf("%d hrs ago", hours)
	} else {
		days := int(d.Hours() / 24)
		return fmt.Sprintf("%d days ago", days)
	}
}
