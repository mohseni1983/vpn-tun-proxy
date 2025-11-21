package hysteria

import (
	"fmt"
	"net"
	"sync"
)

// IPPool manages a pool of IP addresses for clients
type IPPool struct {
	network     *net.IPNet
	available   []string
	allocated   map[string]bool
	mu          sync.Mutex
}

// NewIPPool creates a new IP pool from a CIDR notation
func NewIPPool(cidr string) (*IPPool, error) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR: %w", err)
	}
	
	pool := &IPPool{
		network:   network,
		available: make([]string, 0),
		allocated: make(map[string]bool),
	}
	
	// Generate available IPs
	pool.generateIPs()
	
	return pool, nil
}

// generateIPs generates all available IPs in the network
func (p *IPPool) generateIPs() {
	ip := make(net.IP, len(p.network.IP))
	copy(ip, p.network.IP)
	
	// Start from .2 (skip network address and gateway)
	ip[3] = 2
	
	for p.network.Contains(ip) {
		// Skip broadcast address
		if isLastIP(ip, p.network) {
			break
		}
		
		p.available = append(p.available, ip.String())
		
		// Increment IP
		for i := len(ip) - 1; i >= 0; i-- {
			ip[i]++
			if ip[i] != 0 {
				break
			}
		}
	}
}

// Allocate allocates an IP address from the pool
func (p *IPPool) Allocate() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if len(p.available) == 0 {
		return "", fmt.Errorf("no available IPs in pool")
	}
	
	// Take the first available IP
	ip := p.available[0]
	p.available = p.available[1:]
	p.allocated[ip] = true
	
	return ip, nil
}

// Release releases an IP address back to the pool
func (p *IPPool) Release(ip string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.allocated[ip] {
		delete(p.allocated, ip)
		p.available = append(p.available, ip)
	}
}

// IsAllocated checks if an IP is currently allocated
func (p *IPPool) IsAllocated(ip string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	return p.allocated[ip]
}

// Available returns the number of available IPs
func (p *IPPool) Available() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	return len(p.available)
}

// Allocated returns the number of allocated IPs
func (p *IPPool) Allocated() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	return len(p.allocated)
}

// isLastIP checks if an IP is the last IP in the network (broadcast)
func isLastIP(ip net.IP, network *net.IPNet) bool {
	for i := 0; i < len(ip); i++ {
		if ip[i] != network.IP[i]|^network.Mask[i] {
			return false
		}
	}
	return true
}

