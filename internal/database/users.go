package database

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// CreateUser creates a new user
func (db *DB) CreateUser(username, password, email string, trafficLimit int64, expiresAt *time.Time) (*User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	
	user := &User{
		Username:     username,
		Password:     string(hashedPassword),
		Email:        email,
		Active:       true,
		TrafficLimit: trafficLimit,
		TrafficUsed:  0,
		ExpiresAt:    expiresAt,
	}
	
	if err := db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	
	return user, nil
}

// GetUser retrieves a user by ID
func (db *DB) GetUser(id uint) (*User, error) {
	var user User
	if err := db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername retrieves a user by username
func (db *DB) GetUserByUsername(username string) (*User, error) {
	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetAllUsers retrieves all users
func (db *DB) GetAllUsers() ([]User, error) {
	var users []User
	if err := db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// UpdateUser updates a user
func (db *DB) UpdateUser(user *User) error {
	return db.Save(user).Error
}

// DeleteUser deletes a user
func (db *DB) DeleteUser(id uint) error {
	// Delete related sessions and logs
	db.Where("user_id = ?", id).Delete(&Session{})
	db.Where("user_id = ?", id).Delete(&TrafficLog{})
	
	// Delete user
	return db.Delete(&User{}, id).Error
}

// AuthenticateUser validates username and password
func (db *DB) AuthenticateUser(username, password string) (*User, error) {
	user, err := db.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid password")
	}
	
	if !user.IsValid() {
		return nil, fmt.Errorf("user account is not valid")
	}
	
	return user, nil
}

// UpdateUserPassword updates a user's password
func (db *DB) UpdateUserPassword(userID uint, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	
	return db.Model(&User{}).Where("id = ?", userID).Update("password", string(hashedPassword)).Error
}

// UpdateUserTraffic updates user's traffic usage
func (db *DB) UpdateUserTraffic(userID uint, bytesUsed int64) error {
	return db.Model(&User{}).Where("id = ?", userID).
		UpdateColumn("traffic_used", db.Raw("traffic_used + ?", bytesUsed)).Error
}

// ResetUserTraffic resets user's traffic usage to zero
func (db *DB) ResetUserTraffic(userID uint) error {
	return db.Model(&User{}).Where("id = ?", userID).Update("traffic_used", 0).Error
}

// GetUserStatistics retrieves statistics for a specific user
func (db *DB) GetUserStatistics(userID uint) (*UserStatistics, error) {
	var stats UserStatistics
	stats.UserID = userID
	
	// Get user info
	user, err := db.GetUser(userID)
	if err != nil {
		return nil, err
	}
	stats.Username = user.Username
	
	// Get session count
	var totalSessions, activeSessions int64
	db.Model(&Session{}).Where("user_id = ?", userID).Count(&totalSessions)
	db.Model(&Session{}).Where("user_id = ? AND disconnected_at IS NULL", userID).
		Count(&activeSessions)
	stats.TotalSessions = int(totalSessions)
	stats.ActiveSessions = int(activeSessions)
	
	// Get traffic stats
	var trafficStats struct {
		TotalBytes   int64
		TotalPackets int64
	}
	db.Model(&TrafficLog{}).Where("user_id = ?", userID).
		Select("COALESCE(SUM(bytes), 0) as total_bytes, COALESCE(SUM(packets), 0) as total_packets").
		Scan(&trafficStats)
	stats.TotalBytes = trafficStats.TotalBytes
	stats.TotalPackets = trafficStats.TotalPackets
	
	// Get last connected time
	var lastSession Session
	if err := db.Where("user_id = ?", userID).Order("connected_at DESC").First(&lastSession).Error; err == nil {
		stats.LastConnected = &lastSession.ConnectedAt
	}
	
	return &stats, nil
}

// GetActiveUsers returns list of users with active sessions
func (db *DB) GetActiveUsers() ([]User, error) {
	var users []User
	err := db.Joins("JOIN sessions ON sessions.user_id = users.id").
		Where("sessions.disconnected_at IS NULL").
		Group("users.id").
		Find(&users).Error
	return users, err
}

