package logger

import (
	"time"

	"go.uber.org/zap"
)

// TrafficEntry represents a traffic log entry
type TrafficEntry struct {
	Timestamp time.Time
	UserID    uint
	Username  string
	SessionID uint
	Protocol  string
	SrcIP     string
	SrcPort   int
	DstIP     string
	DstPort   int
	Domain    string
	Bytes     int64
	Packets   int64
	Direction string // inbound, outbound
	Action    string // allow, block, drop
}

// LogTrafficEntry logs a traffic entry
func (l *Logger) LogTrafficEntry(entry *TrafficEntry) {
	if l.trafficLog == nil {
		return
	}

	l.trafficLog.Info("traffic",
		zap.Time("timestamp", entry.Timestamp),
		zap.Uint("user_id", entry.UserID),
		zap.String("username", entry.Username),
		zap.Uint("session_id", entry.SessionID),
		zap.String("protocol", entry.Protocol),
		zap.String("src_ip", entry.SrcIP),
		zap.Int("src_port", entry.SrcPort),
		zap.String("dst_ip", entry.DstIP),
		zap.Int("dst_port", entry.DstPort),
		zap.String("domain", entry.Domain),
		zap.Int64("bytes", entry.Bytes),
		zap.Int64("packets", entry.Packets),
		zap.String("direction", entry.Direction),
		zap.String("action", entry.Action),
	)
}

// LogPacket logs a single packet
func (l *Logger) LogPacket(userID uint, sessionID uint, protocol string, srcIP string, srcPort int, dstIP string, dstPort int, size int) {
	if l.trafficLog == nil {
		return
	}

	entry := &TrafficEntry{
		Timestamp: time.Now(),
		UserID:    userID,
		SessionID: sessionID,
		Protocol:  protocol,
		SrcIP:     srcIP,
		SrcPort:   srcPort,
		DstIP:     dstIP,
		DstPort:   dstPort,
		Bytes:     int64(size),
		Packets:   1,
		Direction: "outbound",
		Action:    "allow",
	}

	l.LogTrafficEntry(entry)
}

// LogConnection logs connection establishment
func (l *Logger) LogConnection(userID uint, sessionID uint, protocol string, dstIP string, dstPort int, domain string) {
	if l.trafficLog == nil {
		return
	}

	entry := &TrafficEntry{
		Timestamp: time.Now(),
		UserID:    userID,
		SessionID: sessionID,
		Protocol:  protocol,
		DstIP:     dstIP,
		DstPort:   dstPort,
		Domain:    domain,
		Direction: "outbound",
		Action:    "allow",
	}

	l.LogTrafficEntry(entry)
}

// LogBlockedConnection logs a blocked connection attempt
func (l *Logger) LogBlockedConnection(userID uint, sessionID uint, protocol string, dstIP string, dstPort int, reason string) {
	if l.trafficLog == nil {
		return
	}

	l.trafficLog.Warn("blocked connection",
		zap.Uint("user_id", userID),
		zap.Uint("session_id", sessionID),
		zap.String("protocol", protocol),
		zap.String("dst_ip", dstIP),
		zap.Int("dst_port", dstPort),
		zap.String("reason", reason),
		zap.String("action", "block"),
	)
}

// LogTrafficStats logs periodic traffic statistics
func (l *Logger) LogTrafficStats(userID uint, sessionID uint, bytesSent, bytesReceived, packetsSent, packetsReceived int64) {
	if l.trafficLog == nil {
		return
	}

	l.trafficLog.Debug("traffic stats",
		zap.Uint("user_id", userID),
		zap.Uint("session_id", sessionID),
		zap.Int64("bytes_sent", bytesSent),
		zap.Int64("bytes_received", bytesReceived),
		zap.Int64("packets_sent", packetsSent),
		zap.Int64("packets_received", packetsReceived),
		zap.Int64("total_bytes", bytesSent+bytesReceived),
	)
}

// LogDNSQuery logs DNS queries
func (l *Logger) LogDNSQuery(userID uint, sessionID uint, domain string, result string) {
	if l.trafficLog == nil {
		return
	}

	l.trafficLog.Debug("dns query",
		zap.Uint("user_id", userID),
		zap.Uint("session_id", sessionID),
		zap.String("domain", domain),
		zap.String("result", result),
	)
}
