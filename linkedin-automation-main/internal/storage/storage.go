// Package storage handles persistent storage of application state
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ConnectionRequest represents a sent connection request
type ConnectionRequest struct {
	ProfileURL    string    `json:"profile_url"`
	Timestamp     time.Time `json:"timestamp"`
	Message       string    `json:"message"`
	Status        string    `json:"status"` // sent, accepted, ignored
	AcceptedDate  time.Time `json:"accepted_date,omitempty"`
}

// Message represents a sent message
type Message struct {
	RecipientURL  string    `json:"recipient_url"`
	Timestamp     time.Time `json:"timestamp"`
	Content       string    `json:"content"`
	Status        string    `json:"status"` // sent, read
	ReadDate      time.Time `json:"read_date,omitempty"`
}

// StorageManager handles persistent storage of application state
type StorageManager struct {
	ConnectionRequests map[string]*ConnectionRequest `json:"connection_requests"`
	Messages           map[string]*Message           `json:"messages"`
	mutex              sync.RWMutex
	filePath           string
}

// NewStorageManager creates a new storage manager
func NewStorageManager(filePath string) *StorageManager {
	sm := &StorageManager{
		ConnectionRequests: make(map[string]*ConnectionRequest),
		Messages:           make(map[string]*Message),
		filePath:           filePath,
	}
	
	// Load existing data if file exists
	sm.load()
	
	return sm
}

// load loads data from the storage file
func (sm *StorageManager) load() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	// Check if file exists
	if _, err := os.Stat(sm.filePath); os.IsNotExist(err) {
		// File doesn't exist, initialize with empty data
		return sm.saveLocked()
	}
	
	// Read file
	data, err := os.ReadFile(sm.filePath)
	if err != nil {
		return fmt.Errorf("failed to read storage file: %w", err)
	}
	
	// Unmarshal JSON
	if err := json.Unmarshal(data, sm); err != nil {
		return fmt.Errorf("failed to unmarshal storage data: %w", err)
	}
	
	return nil
}

// saveLocked saves data to the storage file (assumes mutex is locked)
func (sm *StorageManager) saveLocked() error {
	// Ensure directory exists
	dir := filepath.Dir(sm.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	// Marshal to JSON
	data, err := json.MarshalIndent(sm, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal storage data: %w", err)
	}
	
	// Write to file
	return os.WriteFile(sm.filePath, data, 0644)
}

// save saves data to the storage file
func (sm *StorageManager) save() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	return sm.saveLocked()
}

// AddConnectionRequest adds a new connection request to storage
func (sm *StorageManager) AddConnectionRequest(profileURL, message string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	request := &ConnectionRequest{
		ProfileURL: profileURL,
		Timestamp:  time.Now(),
		Message:    message,
		Status:     "sent",
	}
	
	sm.ConnectionRequests[profileURL] = request
	
	return sm.saveLocked()
}

// UpdateConnectionRequestStatus updates the status of a connection request
func (sm *StorageManager) UpdateConnectionRequestStatus(profileURL, status string, acceptedDate time.Time) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	request, exists := sm.ConnectionRequests[profileURL]
	if !exists {
		return fmt.Errorf("connection request not found for profile: %s", profileURL)
	}
	
	request.Status = status
	if status == "accepted" {
		request.AcceptedDate = acceptedDate
	}
	
	return sm.saveLocked()
}

// GetConnectionRequests returns all connection requests
func (sm *StorageManager) GetConnectionRequests() map[string]*ConnectionRequest {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	// Create a copy to avoid concurrency issues
	result := make(map[string]*ConnectionRequest)
	for k, v := range sm.ConnectionRequests {
		result[k] = v
	}
	
	return result
}

// AddMessage adds a new message to storage
func (sm *StorageManager) AddMessage(recipientURL, content string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	message := &Message{
		RecipientURL: recipientURL,
		Timestamp:    time.Now(),
		Content:      content,
		Status:       "sent",
	}
	
	sm.Messages[recipientURL] = message
	
	return sm.saveLocked()
}

// UpdateMessageStatus updates the status of a message
func (sm *StorageManager) UpdateMessageStatus(recipientURL, status string, readDate time.Time) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	message, exists := sm.Messages[recipientURL]
	if !exists {
		return fmt.Errorf("message not found for recipient: %s", recipientURL)
	}
	
	message.Status = status
	if status == "read" {
		message.ReadDate = readDate
	}
	
	return sm.saveLocked()
}

// GetMessages returns all messages
func (sm *StorageManager) GetMessages() map[string]*Message {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	// Create a copy to avoid concurrency issues
	result := make(map[string]*Message)
	for k, v := range sm.Messages {
		result[k] = v
	}
	
	return result
}

// GetSentConnectionRequestsCount returns the count of connection requests sent today
func (sm *StorageManager) GetSentConnectionRequestsCount() int {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	count := 0
	today := time.Now().Truncate(24 * time.Hour)
	
	for _, request := range sm.ConnectionRequests {
		if request.Timestamp.Truncate(24*time.Hour).Equal(today) && request.Status == "sent" {
			count++
		}
	}
	
	return count
}

// IsProfileConnected checks if we've already sent a connection request to a profile
func (sm *StorageManager) IsProfileConnected(profileURL string) bool {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	_, exists := sm.ConnectionRequests[profileURL]
	return exists
}