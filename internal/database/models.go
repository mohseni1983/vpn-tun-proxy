package database

import (
	"time"
)

// User represents a VPN user
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"unique;not null" json:"username"`
	Password     string    `gorm:"not null" json:"-"` // bcrypt hash
	Email        string    `gorm:"unique" json:"email"`
	Active       bool      `gorm:"default:true" json:"active"`
	TrafficLimit int64     `gorm:"default:0" json:"traffic_limit"` // bytes, 0 = unlimited
	TrafficUsed  int64     `gorm:"default:0" json:"traffic_used"`  // bytes
	ExpiresAt    *time.Time `json:"expires_at"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	
	// Relations
	Sessions    []Session    `gorm:"foreignKey:UserID" json:"-"`
	TrafficLogs []TrafficLog `gorm:"foreignKey:UserID" json:"-"`
}

// IsExpired checks if the user account has expired
func (u *User) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*u.ExpiresAt)
}

// HasExceededTrafficLimit checks if user has exceeded traffic limit
func (u *User) HasExceededTrafficLimit() bool {
	if u.TrafficLimit == 0 {
		return false // unlimited
	}
	return u.TrafficUsed >= u.TrafficLimit
}

// IsValid checks if user can connect
func (u *User) IsValid() bool {
	return u.Active && !u.IsExpired() && !u.HasExceededTrafficLimit()
}

// Session represents an active connection session
type Session struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	UserID          uint       `gorm:"not null;index" json:"user_id"`
	IPAddress       string     `gorm:"not null" json:"ip_address"`
	ClientAddr      string     `json:"client_addr"`
	ConnectedAt     time.Time  `gorm:"autoCreateTime" json:"connected_at"`
	DisconnectedAt  *time.Time `json:"disconnected_at"`
	BytesSent       int64      `gorm:"default:0" json:"bytes_sent"`
	BytesReceived   int64      `gorm:"default:0" json:"bytes_received"`
	PacketsSent     int64      `gorm:"default:0" json:"packets_sent"`
	PacketsReceived int64      `gorm:"default:0" json:"packets_received"`
	
	// Relations
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// IsActive checks if the session is still active
func (s *Session) IsActive() bool {
	return s.DisconnectedAt == nil
}

// Duration returns the session duration
func (s *Session) Duration() time.Duration {
	if s.DisconnectedAt == nil {
		return time.Since(s.ConnectedAt)
	}
	return s.DisconnectedAt.Sub(s.ConnectedAt)
}

// TotalBytes returns total bytes transferred
func (s *Session) TotalBytes() int64 {
	return s.BytesSent + s.BytesReceived
}

// TrafficLog represents detailed traffic logging
type TrafficLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	SessionID uint      `gorm:"not null;index" json:"session_id"`
	Timestamp time.Time `gorm:"autoCreateTime;index" json:"timestamp"`
	Protocol  string    `gorm:"not null" json:"protocol"` // tcp, udp, icmp
	SrcIP     string    `gorm:"not null" json:"src_ip"`
	SrcPort   int       `json:"src_port"`
	DstIP     string    `gorm:"not null;index" json:"dst_ip"`
	DstPort   int       `gorm:"index" json:"dst_port"`
	Domain    string    `gorm:"index" json:"domain,omitempty"`
	Bytes     int64     `gorm:"default:0" json:"bytes"`
	Packets   int64     `gorm:"default:0" json:"packets"`
	Action    string    `json:"action"` // allow, block, drop
	
	// Relations
	User    User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Session Session `gorm:"foreignKey:SessionID" json:"session,omitempty"`
}

// AdminUser represents an admin user for the web interface
type AdminUser struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"` // bcrypt hash
	Email     string    `gorm:"unique" json:"email"`
	Role      string    `gorm:"not null;default:admin" json:"role"` // admin, viewer
	Active    bool      `gorm:"default:true" json:"active"`
	LastLogin *time.Time `json:"last_login"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// SystemConfig represents system configuration stored in database
type SystemConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"unique;not null" json:"key"`
	Value     string    `gorm:"not null" json:"value"`
	Type      string    `gorm:"not null" json:"type"` // string, int, bool, json
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Statistics represents aggregated statistics
type Statistics struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Date           time.Time `gorm:"unique;not null;index" json:"date"`
	TotalUsers     int       `json:"total_users"`
	ActiveUsers    int       `json:"active_users"`
	TotalSessions  int       `json:"total_sessions"`
	TotalBytes     int64     `json:"total_bytes"`
	TotalPackets   int64     `json:"total_packets"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// UserStatistics represents per-user statistics
type UserStatistics struct {
	UserID        uint
	Username      string
	TotalSessions int
	ActiveSessions int
	TotalBytes    int64
	TotalPackets  int64
	LastConnected *time.Time
}

