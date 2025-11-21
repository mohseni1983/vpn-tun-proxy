package tun

import (
	"fmt"
	"net"
	"os/exec"
	"strings"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/logger"
	"github.com/songgao/water"
)

// Device represents a TUN network device
type Device struct {
	config *config.TUNConfig
	logger *logger.Logger
	iface  *water.Interface
	ipNet  *net.IPNet
	mtu    int
}

// NewDevice creates a new TUN device
func NewDevice(cfg *config.TUNConfig, log *logger.Logger) (*Device, error) {
	// Parse the address to get IP and network
	ip, ipNet, err := net.ParseCIDR(cfg.Address)
	if err != nil {
		return nil, fmt.Errorf("invalid TUN address: %w", err)
	}

	// Create TUN interface
	ifaceConfig := water.Config{
		DeviceType: water.TUN,
	}

	// Set interface name if specified
	if cfg.Name != "" {
		ifaceConfig.Name = cfg.Name
	}

	iface, err := water.New(ifaceConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create TUN device: %w", err)
	}

	dev := &Device{
		config: cfg,
		logger: log,
		iface:  iface,
		ipNet:  ipNet,
		mtu:    cfg.MTU,
	}

	// Configure the interface
	if err := dev.configure(ip); err != nil {
		iface.Close()
		return nil, fmt.Errorf("failed to configure TUN device: %w", err)
	}

	log.Info("TUN device created",
		logger.String("name", iface.Name()),
		logger.String("address", cfg.Address),
		logger.Int("mtu", cfg.MTU),
	)

	return dev, nil
}

// configure sets up the TUN interface
func (d *Device) configure(ip net.IP) error {
	name := d.iface.Name()

	// Set IP address
	cmd := exec.Command("ip", "addr", "add", d.config.Address, "dev", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set IP address: %w, output: %s", err, output)
	}

	// Set MTU
	cmd = exec.Command("ip", "link", "set", "dev", name, "mtu", fmt.Sprintf("%d", d.mtu))
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set MTU: %w, output: %s", err, output)
	}

	// Bring interface up
	cmd = exec.Command("ip", "link", "set", "dev", name, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring interface up: %w, output: %s", err, output)
	}

	// Add routes if specified
	for _, route := range d.config.Routes {
		if err := d.addRoute(route); err != nil {
			d.logger.Warn("failed to add route",
				logger.String("route", route),
				logger.Error(err),
			)
		}
	}

	return nil
}

// addRoute adds a route to the routing table
func (d *Device) addRoute(route string) error {
	name := d.iface.Name()
	cmd := exec.Command("ip", "route", "add", route, "dev", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add route: %w, output: %s", err, output)
	}
	return nil
}

// Read reads a packet from the TUN device
func (d *Device) Read(buf []byte) (int, error) {
	return d.iface.Read(buf)
}

// Write writes a packet to the TUN device
func (d *Device) Write(buf []byte) (int, error) {
	return d.iface.Write(buf)
}

// Close closes the TUN device
func (d *Device) Close() error {
	if d.iface != nil {
		d.logger.Info("closing TUN device",
			logger.String("name", d.iface.Name()),
		)
		return d.iface.Close()
	}
	return nil
}

// Name returns the interface name
func (d *Device) Name() string {
	if d.iface != nil {
		return d.iface.Name()
	}
	return ""
}

// MTU returns the interface MTU
func (d *Device) MTU() int {
	return d.mtu
}

// IP returns the interface IP address
func (d *Device) IP() net.IP {
	return d.ipNet.IP
}

// Network returns the interface network
func (d *Device) Network() *net.IPNet {
	return d.ipNet
}

// IsIPv4 checks if the device is using IPv4
func (d *Device) IsIPv4() bool {
	return d.ipNet.IP.To4() != nil
}

// SetupNAT configures NAT for the TUN device (if needed)
func (d *Device) SetupNAT() error {
	name := d.iface.Name()

	// Enable IP forwarding
	cmd := exec.Command("sysctl", "-w", "net.ipv4.ip_forward=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to enable IP forwarding: %w, output: %s", err, output)
	}

	// Setup NAT rules (iptables)
	cmd = exec.Command("iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", d.config.Address, "-j", "MASQUERADE")
	if output, err := cmd.CombinedOutput(); err != nil {
		// Check if rule already exists
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("failed to add NAT rule: %w, output: %s", err, output)
		}
	}

	// Allow forwarding
	cmd = exec.Command("iptables", "-A", "FORWARD", "-i", name, "-j", "ACCEPT")
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("failed to add FORWARD rule: %w, output: %s", err, output)
		}
	}

	cmd = exec.Command("iptables", "-A", "FORWARD", "-o", name, "-j", "ACCEPT")
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("failed to add FORWARD rule: %w, output: %s", err, output)
		}
	}

	d.logger.Info("NAT configured for TUN device",
		logger.String("name", name),
	)

	return nil
}

// CleanupNAT removes NAT rules
func (d *Device) CleanupNAT() error {
	name := d.iface.Name()

	// Remove NAT rules (best effort)
	exec.Command("iptables", "-t", "nat", "-D", "POSTROUTING",
		"-s", d.config.Address, "-j", "MASQUERADE").Run()
	exec.Command("iptables", "-D", "FORWARD", "-i", name, "-j", "ACCEPT").Run()
	exec.Command("iptables", "-D", "FORWARD", "-o", name, "-j", "ACCEPT").Run()

	return nil
}
