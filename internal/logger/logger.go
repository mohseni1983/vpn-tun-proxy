package logger

import (
	"fmt"
	"os"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger wraps zap.Logger with additional functionality
type Logger struct {
	*zap.Logger
	sugar       *zap.SugaredLogger
	trafficLog  *zap.Logger
	trafficFile *lumberjack.Logger
}

// New creates a new logger instance
func New(cfg *config.LoggingConfig) (*Logger, error) {
	// Configure log level
	level := zapcore.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	// Configure encoders
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Configure file output with rotation
	fileWriter := &lumberjack.Logger{
		Filename:   cfg.File,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}

	// Create cores
	cores := []zapcore.Core{
		// Console output
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			level,
		),
		// File output
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(fileWriter),
			level,
		),
	}

	// Create main logger
	core := zapcore.NewTee(cores...)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	l := &Logger{
		Logger: logger,
		sugar:  logger.Sugar(),
	}

	// Configure traffic logger if enabled
	if cfg.TrafficLog {
		trafficFile := &lumberjack.Logger{
			Filename:   cfg.TrafficFile,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}

		trafficCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(trafficFile),
			zapcore.DebugLevel,
		)

		l.trafficLog = zap.New(trafficCore)
		l.trafficFile = trafficFile
	}

	return l, nil
}

// Sugar returns the sugared logger for more convenient logging
func (l *Logger) Sugar() *zap.SugaredLogger {
	return l.sugar
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	if err := l.Logger.Sync(); err != nil {
		return err
	}
	if l.trafficLog != nil {
		if err := l.trafficLog.Sync(); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the logger and flushes buffered entries
func (l *Logger) Close() error {
	if err := l.Sync(); err != nil {
		return err
	}
	if l.trafficFile != nil {
		if err := l.trafficFile.Close(); err != nil {
			return err
		}
	}
	return nil
}

// WithField returns a new logger with the specified field
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		Logger:     l.Logger.With(zap.Any(key, value)),
		sugar:      l.sugar.With(key, value),
		trafficLog: l.trafficLog,
	}
}

// WithFields returns a new logger with the specified fields
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	zapFields := make([]zap.Field, 0, len(fields))
	sugarFields := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		zapFields = append(zapFields, zap.Any(k, v))
		sugarFields = append(sugarFields, k, v)
	}
	return &Logger{
		Logger:     l.Logger.With(zapFields...),
		sugar:      l.sugar.With(sugarFields...),
		trafficLog: l.trafficLog,
	}
}

// LogTraffic logs traffic information
func (l *Logger) LogTraffic(fields map[string]interface{}) {
	if l.trafficLog == nil {
		return
	}

	zapFields := make([]zap.Field, 0, len(fields))
	for k, v := range fields {
		zapFields = append(zapFields, zap.Any(k, v))
	}

	l.trafficLog.Info("traffic", zapFields...)
}

// GetDefault returns a default logger for basic usage
func GetDefault() *Logger {
	cfg := &config.LoggingConfig{
		Level:      "info",
		File:       "vpn-tun-proxy.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
	}

	logger, err := New(cfg)
	if err != nil {
		// Fallback to basic logger
		zapLogger, _ := zap.NewDevelopment()
		return &Logger{
			Logger: zapLogger,
			sugar:  zapLogger.Sugar(),
		}
	}

	return logger
}

// Helper functions for common logging patterns

// LogConnectionStart logs when a connection is established
func (l *Logger) LogConnectionStart(userID uint, username, ipAddress, clientAddr string) {
	l.Info("connection established",
		zap.Uint("user_id", userID),
		zap.String("username", username),
		zap.String("ip_address", ipAddress),
		zap.String("client_addr", clientAddr),
	)
}

// LogConnectionEnd logs when a connection is closed
func (l *Logger) LogConnectionEnd(userID uint, username string, duration string, bytesUp, bytesDown int64) {
	l.Info("connection closed",
		zap.Uint("user_id", userID),
		zap.String("username", username),
		zap.String("duration", duration),
		zap.Int64("bytes_up", bytesUp),
		zap.Int64("bytes_down", bytesDown),
		zap.Int64("total_bytes", bytesUp+bytesDown),
	)
}

// LogAuthSuccess logs successful authentication
func (l *Logger) LogAuthSuccess(username, ipAddress string) {
	l.Info("authentication successful",
		zap.String("username", username),
		zap.String("ip_address", ipAddress),
	)
}

// LogAuthFailure logs failed authentication
func (l *Logger) LogAuthFailure(username, ipAddress, reason string) {
	l.Warn("authentication failed",
		zap.String("username", username),
		zap.String("ip_address", ipAddress),
		zap.String("reason", reason),
	)
}

// LogError logs an error with context
func (l *Logger) LogError(operation string, err error, fields ...zap.Field) {
	allFields := append([]zap.Field{
		zap.String("operation", operation),
		zap.Error(err),
	}, fields...)
	l.Error("operation failed", allFields...)
}

// LogSystemEvent logs system-level events
func (l *Logger) LogSystemEvent(event string, fields ...zap.Field) {
	allFields := append([]zap.Field{zap.String("event", event)}, fields...)
	l.Info("system event", allFields...)
}

// NewNop returns a no-op logger for testing
func NewNop() *Logger {
	return &Logger{
		Logger: zap.NewNop(),
		sugar:  zap.NewNop().Sugar(),
	}
}

// Example returns a logger with example configuration
func Example() (*Logger, error) {
	cfg := &config.LoggingConfig{
		Level:       "info",
		File:        "/tmp/vpn-tun-proxy.log",
		MaxSize:     100,
		MaxBackups:  3,
		MaxAge:      28,
		Compress:    true,
		TrafficLog:  true,
		TrafficFile: "/tmp/vpn-tun-proxy-traffic.log",
	}
	return New(cfg)
}

// LogRequest logs HTTP request
func (l *Logger) LogRequest(method, path, clientIP string, statusCode int, duration int64) {
	l.Info("http request",
		zap.String("method", method),
		zap.String("path", path),
		zap.String("client_ip", clientIP),
		zap.Int("status", statusCode),
		zap.Int64("duration_ms", duration),
	)
}

// LogAPIError logs API errors
func (l *Logger) LogAPIError(method, path string, err error, statusCode int) {
	l.Error("api error",
		zap.String("method", method),
		zap.String("path", path),
		zap.Error(err),
		zap.Int("status", statusCode),
	)
}

// Format provides formatted logging similar to fmt.Printf
func (l *Logger) Format(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	switch level {
	case "debug":
		l.Debug(msg)
	case "info":
		l.Info(msg)
	case "warn":
		l.Warn(msg)
	case "error":
		l.Error(msg)
	default:
		l.Info(msg)
	}
}
