package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Load reads and parses the configuration file
func Load(configPath string) (*Config, error) {
	// Start with defaults
	cfg := GetDefaults()
	
	// If no config path provided, try to find it
	if configPath == "" {
		configPath = findConfigFile()
	}
	
	if configPath != "" {
		// Setup viper to read config file
		viper.SetConfigFile(configPath)
		
		// Read the config file
		if err := viper.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		
		// Unmarshal into config struct
		if err := viper.Unmarshal(cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %w", err)
		}
	}
	
	// Override with environment variables
	loadEnvOverrides(cfg)
	
	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	
	return cfg, nil
}

// findConfigFile looks for config file in standard locations
func findConfigFile() string {
	locations := []string{
		"./config.yaml",
		"./configs/config.yaml",
		"/etc/vpn-tun-proxy/config.yaml",
		"/app/config.yaml",
	}
	
	for _, path := range locations {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	
	return ""
}

// loadEnvOverrides applies environment variable overrides
func loadEnvOverrides(cfg *Config) {
	// Server
	if val := os.Getenv("VPN_SERVER_LISTEN"); val != "" {
		cfg.Server.ListenAddr = val
	}
	if val := os.Getenv("VPN_SERVER_TLS_CERT"); val != "" {
		cfg.Server.TLSCert = val
	}
	if val := os.Getenv("VPN_SERVER_TLS_KEY"); val != "" {
		cfg.Server.TLSKey = val
	}
	
	// TUN
	if val := os.Getenv("VPN_TUN_NAME"); val != "" {
		cfg.TUN.Name = val
	}
	if val := os.Getenv("VPN_TUN_ADDRESS"); val != "" {
		cfg.TUN.Address = val
	}
	if val := os.Getenv("VPN_TUN_DNS"); val != "" {
		cfg.TUN.DNS = strings.Split(val, ",")
	}
	
	// Proxy
	if val := os.Getenv("VPN_PROXY_TYPE"); val != "" {
		cfg.Proxy.Type = val
	}
	if val := os.Getenv("VPN_PROXY_ADDRESS"); val != "" {
		cfg.Proxy.Address = val
	}
	if val := os.Getenv("VPN_PROXY_USERNAME"); val != "" {
		cfg.Proxy.Username = val
	}
	if val := os.Getenv("VPN_PROXY_PASSWORD"); val != "" {
		cfg.Proxy.Password = val
	}
	
	// Database
	if val := os.Getenv("VPN_DB_TYPE"); val != "" {
		cfg.Database.Type = val
	}
	if val := os.Getenv("VPN_DB_PATH"); val != "" {
		cfg.Database.Path = val
	}
	if val := os.Getenv("VPN_DB_DSN"); val != "" {
		cfg.Database.DSN = val
	}
	
	// Web
	if val := os.Getenv("VPN_WEB_LISTEN"); val != "" {
		cfg.Web.Listen = val
	}
	if val := os.Getenv("VPN_WEB_ADMIN_USER"); val != "" {
		cfg.Web.AdminUsername = val
	}
	if val := os.Getenv("VPN_WEB_ADMIN_PASS"); val != "" {
		cfg.Web.AdminPassword = val
	}
	if val := os.Getenv("VPN_WEB_JWT_SECRET"); val != "" {
		cfg.Web.JWTSecret = val
	}
	
	// Logging
	if val := os.Getenv("VPN_LOG_LEVEL"); val != "" {
		cfg.Logging.Level = val
	}
	if val := os.Getenv("VPN_LOG_FILE"); val != "" {
		cfg.Logging.File = val
	}
}

// LoadFromBytes loads configuration from byte array (useful for testing)
func LoadFromBytes(data []byte) (*Config, error) {
	cfg := GetDefaults()
	
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(strings.NewReader(string(data))); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	
	return cfg, nil
}

