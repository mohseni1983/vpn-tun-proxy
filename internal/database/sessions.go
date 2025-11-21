package database

import (
	"fmt"
	"time"
)

// CreateSession creates a new session
func (db *DB) CreateSession(userID uint, ipAddress, clientAddr string) (*Session, error) {
	session := &Session{
		UserID:     userID,
		IPAddress:  ipAddress,
		ClientAddr: clientAddr,
	}
	
	if err := db.Create(session).Error; err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	
	return session, nil
}

// GetSession retrieves a session by ID
func (db *DB) GetSession(id uint) (*Session, error) {
	var session Session
	if err := db.Preload("User").First(&session, id).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

// GetUserSessions retrieves all sessions for a user
func (db *DB) GetUserSessions(userID uint) ([]Session, error) {
	var sessions []Session
	if err := db.Where("user_id = ?", userID).Order("connected_at DESC").Find(&sessions).Error; err != nil {
		return nil, err
	}
	return sessions, nil
}

// GetActiveSessions retrieves all active sessions
func (db *DB) GetActiveSessions() ([]Session, error) {
	var sessions []Session
	if err := db.Preload("User").Where("disconnected_at IS NULL").Find(&sessions).Error; err != nil {
		return nil, err
	}
	return sessions, nil
}

// GetActiveUserSessions retrieves active sessions for a specific user
func (db *DB) GetActiveUserSessions(userID uint) ([]Session, error) {
	var sessions []Session
	if err := db.Where("user_id = ? AND disconnected_at IS NULL", userID).Find(&sessions).Error; err != nil {
		return nil, err
	}
	return sessions, nil
}

// UpdateSessionTraffic updates session traffic statistics
func (db *DB) UpdateSessionTraffic(sessionID uint, bytesSent, bytesReceived, packetsSent, packetsReceived int64) error {
	updates := map[string]interface{}{
		"bytes_sent":       db.Raw("bytes_sent + ?", bytesSent),
		"bytes_received":   db.Raw("bytes_received + ?", bytesReceived),
		"packets_sent":     db.Raw("packets_sent + ?", packetsSent),
		"packets_received": db.Raw("packets_received + ?", packetsReceived),
	}
	
	return db.Model(&Session{}).Where("id = ?", sessionID).UpdateColumns(updates).Error
}

// CloseSession marks a session as disconnected
func (db *DB) CloseSession(sessionID uint) error {
	now := time.Now()
	return db.Model(&Session{}).Where("id = ?", sessionID).Update("disconnected_at", now).Error
}

// CloseUserSessions closes all active sessions for a user
func (db *DB) CloseUserSessions(userID uint) error {
	now := time.Now()
	return db.Model(&Session{}).Where("user_id = ? AND disconnected_at IS NULL", userID).
		Update("disconnected_at", now).Error
}

// CloseAllSessions closes all active sessions
func (db *DB) CloseAllSessions() error {
	now := time.Now()
	return db.Model(&Session{}).Where("disconnected_at IS NULL").Update("disconnected_at", now).Error
}

