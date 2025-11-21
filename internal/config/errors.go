package config

import "fmt"

// ConfigError represents a configuration error
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error: %s", e.Message)
}

// ErrInvalidConfig creates a new configuration error
func ErrInvalidConfig(message string) error {
	return &ConfigError{Message: message}
}
