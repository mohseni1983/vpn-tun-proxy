package database

import (
	"fmt"
	"time"
)

// CreateTrafficLog creates a new traffic log entry
func (db *DB) CreateTrafficLog(log *TrafficLog) error {
	return db.Create(log).Error
}

// CreateTrafficLogBatch creates multiple traffic log entries in a batch
func (db *DB) CreateTrafficLogBatch(logs []TrafficLog) error {
	if len(logs) == 0 {
		return nil
	}
	return db.CreateInBatches(logs, 100).Error
}

// GetTrafficLogs retrieves traffic logs with optional filters
func (db *DB) GetTrafficLogs(userID *uint, sessionID *uint, startTime, endTime *time.Time, limit int) ([]TrafficLog, error) {
	query := db.DB.Preload("User").Preload("Session")
	
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	
	if sessionID != nil {
		query = query.Where("session_id = ?", *sessionID)
	}
	
	if startTime != nil {
		query = query.Where("timestamp >= ?", *startTime)
	}
	
	if endTime != nil {
		query = query.Where("timestamp <= ?", *endTime)
	}
	
	query = query.Order("timestamp DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	var logs []TrafficLog
	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}
	
	return logs, nil
}

// GetUserTrafficSummary returns traffic summary for a user
func (db *DB) GetUserTrafficSummary(userID uint, startTime, endTime time.Time) (map[string]int64, error) {
	var result struct {
		TotalBytes   int64
		TotalPackets int64
		TCPBytes     int64
		UDPBytes     int64
		ICMPBytes    int64
	}
	
	err := db.Model(&TrafficLog{}).
		Select(`
			COALESCE(SUM(bytes), 0) as total_bytes,
			COALESCE(SUM(packets), 0) as total_packets,
			COALESCE(SUM(CASE WHEN protocol = 'tcp' THEN bytes ELSE 0 END), 0) as tcp_bytes,
			COALESCE(SUM(CASE WHEN protocol = 'udp' THEN bytes ELSE 0 END), 0) as udp_bytes,
			COALESCE(SUM(CASE WHEN protocol = 'icmp' THEN bytes ELSE 0 END), 0) as icmp_bytes
		`).
		Where("user_id = ? AND timestamp BETWEEN ? AND ?", userID, startTime, endTime).
		Scan(&result).Error
	
	if err != nil {
		return nil, err
	}
	
	summary := map[string]int64{
		"total_bytes":   result.TotalBytes,
		"total_packets": result.TotalPackets,
		"tcp_bytes":     result.TCPBytes,
		"udp_bytes":     result.UDPBytes,
		"icmp_bytes":    result.ICMPBytes,
	}
	
	return summary, nil
}

// GetTopDestinations returns most accessed destinations
func (db *DB) GetTopDestinations(userID *uint, limit int, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	query := db.Model(&TrafficLog{}).
		Select("dst_ip, domain, COALESCE(SUM(bytes), 0) as total_bytes, COUNT(*) as count").
		Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	
	query = query.Group("dst_ip, domain").Order("total_bytes DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	var results []map[string]interface{}
	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}
	
	return results, nil
}

// GetProtocolDistribution returns traffic distribution by protocol
func (db *DB) GetProtocolDistribution(userID *uint, startTime, endTime time.Time) (map[string]int64, error) {
	query := db.Model(&TrafficLog{}).
		Select("protocol, COALESCE(SUM(bytes), 0) as total_bytes").
		Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	
	query = query.Group("protocol")
	
	var results []struct {
		Protocol   string
		TotalBytes int64
	}
	
	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}
	
	distribution := make(map[string]int64)
	for _, r := range results {
		distribution[r.Protocol] = r.TotalBytes
	}
	
	return distribution, nil
}

// GetHourlyTraffic returns traffic statistics grouped by hour
func (db *DB) GetHourlyTraffic(userID *uint, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	query := db.Model(&TrafficLog{})
	
	// SQLite and PostgreSQL have different date functions
	var timeGroup string
	if db.Dialector.Name() == "sqlite" {
		timeGroup = "strftime('%Y-%m-%d %H:00:00', timestamp)"
	} else {
		timeGroup = "date_trunc('hour', timestamp)"
	}
	
	query = query.Select(fmt.Sprintf(`
		%s as hour,
		COALESCE(SUM(bytes), 0) as total_bytes,
		COALESCE(SUM(packets), 0) as total_packets,
		COUNT(*) as request_count
	`, timeGroup)).
		Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	
	query = query.Group("hour").Order("hour")
	
	var results []map[string]interface{}
	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}
	
	return results, nil
}

// GetDailyTraffic returns traffic statistics grouped by day
func (db *DB) GetDailyTraffic(userID *uint, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	query := db.Model(&TrafficLog{})
	
	// SQLite and PostgreSQL have different date functions
	var timeGroup string
	if db.Dialector.Name() == "sqlite" {
		timeGroup = "date(timestamp)"
	} else {
		timeGroup = "date_trunc('day', timestamp)"
	}
	
	query = query.Select(fmt.Sprintf(`
		%s as day,
		COALESCE(SUM(bytes), 0) as total_bytes,
		COALESCE(SUM(packets), 0) as total_packets,
		COUNT(*) as request_count
	`, timeGroup)).
		Where("timestamp BETWEEN ? AND ?", startTime, endTime)
	
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	
	query = query.Group("day").Order("day")
	
	var results []map[string]interface{}
	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}
	
	return results, nil
}

