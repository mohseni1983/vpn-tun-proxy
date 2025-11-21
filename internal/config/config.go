package config

import "time"

// Config represents the main application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Hysteria HysteriaConfig `mapstructure:"hysteria"`
	TUN      TUNConfig      `mapstructure:"tun"`
	Proxy    ProxyConfig    `mapstructure:"proxy"`
	Database DatabaseConfig `mapstructure:"database"`
	Web      WebConfig      `mapstructure:"web"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

// ServerConfig contains server-level configuration
type ServerConfig struct {
	ListenAddr string `mapstructure:"listen_addr"`
	TLSCert    string `mapstructure:"tls_cert"`
	TLSKey     string `mapstructure:"tls_key"`
}

// HysteriaConfig contains Hysteria2-specific configuration
type HysteriaConfig struct {
	Obfs      string          `mapstructure:"obfs"`
	Bandwidth BandwidthConfig `mapstructure:"bandwidth"`
	QUIC      QUICConfig      `mapstructure:"quic"`
	ACL       string          `mapstructure:"acl"`
}

// BandwidthConfig defines bandwidth limits
type BandwidthConfig struct {
	Up   string `mapstructure:"up"`
	Down string `mapstructure:"down"`
}

// QUICConfig contains QUIC protocol settings
type QUICConfig struct {
	InitStreamReceiveWindow uint64        `mapstructure:"init_stream_receive_window"`
	MaxStreamReceiveWindow  uint64        `mapstructure:"max_stream_receive_window"`
	InitConnReceiveWindow   uint64        `mapstructure:"init_conn_receive_window"`
	MaxConnReceiveWindow    uint64        `mapstructure:"max_conn_receive_window"`
	MaxIdleTimeout          time.Duration `mapstructure:"max_idle_timeout"`
	MaxIncomingStreams      int64         `mapstructure:"max_incoming_streams"`
	DisablePathMTUDiscovery bool          `mapstructure:"disable_path_mtu_discovery"`
}

// TUNConfig contains TUN interface configuration
type TUNConfig struct {
	Name    string   `mapstructure:"name"`
	Address string   `mapstructure:"address"`
	MTU     int      `mapstructure:"mtu"`
	DNS     []string `mapstructure:"dns"`
	Routes  []string `mapstructure:"routes"`
}

// ProxyConfig contains upstream proxy configuration
type ProxyConfig struct {
	Type     string `mapstructure:"type"` // socks5, http
	Address  string `mapstructure:"address"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Timeout  int    `mapstructure:"timeout"` // seconds
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Type     string `mapstructure:"type"` // sqlite, postgres
	Path     string `mapstructure:"path"` // for sqlite
	DSN      string `mapstructure:"dsn"`  // for postgres
	MaxConns int    `mapstructure:"max_conns"`
	LogMode  bool   `mapstructure:"log_mode"`
}

// WebConfig contains web server configuration
type WebConfig struct {
	Listen        string `mapstructure:"listen"`
	AdminUsername string `mapstructure:"admin_username"`
	AdminPassword string `mapstructure:"admin_password"`
	JWTSecret     string `mapstructure:"jwt_secret"`
	EnableCORS    bool   `mapstructure:"enable_cors"`
	StaticDir     string `mapstructure:"static_dir"`
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	Level       string `mapstructure:"level"` // debug, info, warn, error
	File        string `mapstructure:"file"`
	MaxSize     int    `mapstructure:"max_size"` // MB
	MaxBackups  int    `mapstructure:"max_backups"`
	MaxAge      int    `mapstructure:"max_age"` // days
	Compress    bool   `mapstructure:"compress"`
	TrafficLog  bool   `mapstructure:"traffic_log"`
	TrafficFile string `mapstructure:"traffic_file"`
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Add validation logic here
	// For now, we'll implement basic checks
	if c.Server.ListenAddr == "" {
		return ErrInvalidConfig("server.listen_addr is required")
	}

	if c.TUN.Name == "" {
		return ErrInvalidConfig("tun.name is required")
	}

	if c.TUN.Address == "" {
		return ErrInvalidConfig("tun.address is required")
	}

	if c.Proxy.Address == "" {
		return ErrInvalidConfig("proxy.address is required")
	}

	if c.Database.Type == "" {
		return ErrInvalidConfig("database.type is required")
	}

	if c.Web.JWTSecret == "" {
		return ErrInvalidConfig("web.jwt_secret is required")
	}

	return nil
}

// GetDefaults returns a configuration with default values
func GetDefaults() *Config {
	return &Config{
		Server: ServerConfig{
			ListenAddr: ":443",
		},
		Hysteria: HysteriaConfig{
			Obfs: "salamander",
			Bandwidth: BandwidthConfig{
				Up:   "100 mbps",
				Down: "100 mbps",
			},
			QUIC: QUICConfig{
				InitStreamReceiveWindow: 8388608,
				MaxStreamReceiveWindow:  8388608,
				InitConnReceiveWindow:   20971520,
				MaxConnReceiveWindow:    20971520,
				MaxIdleTimeout:          30 * time.Second,
				MaxIncomingStreams:      1024,
			},
		},
		TUN: TUNConfig{
			Name:    "tun0",
			Address: "10.0.0.1/24",
			MTU:     1500,
			DNS:     []string{"8.8.8.8", "1.1.1.1"},
		},
		Proxy: ProxyConfig{
			Type:    "socks5",
			Timeout: 30,
		},
		Database: DatabaseConfig{
			Type:     "sqlite",
			Path:     "/data/vpn.db",
			MaxConns: 10,
			LogMode:  false,
		},
		Web: WebConfig{
			Listen:     ":8080",
			EnableCORS: true,
			StaticDir:  "/var/www",
		},
		Logging: LoggingConfig{
			Level:      "info",
			File:       "/var/log/vpn-tun-proxy.log",
			MaxSize:    100,
			MaxBackups: 3,
			MaxAge:     28,
			Compress:   true,
			TrafficLog: true,
		},
	}
}
