package tun

import (
	"encoding/binary"
	"fmt"
	"net"
)

const (
	// IP protocol numbers
	ProtocolICMP = 1
	ProtocolTCP  = 6
	ProtocolUDP  = 17

	// IPv4 header minimum length
	IPv4HeaderMinLen = 20
)

// IPPacket represents a parsed IP packet
type IPPacket struct {
	Version    uint8
	Protocol   uint8
	SrcIP      net.IP
	DstIP      net.IP
	SrcPort    uint16
	DstPort    uint16
	HeaderLen  int
	TotalLen   int
	Data       []byte
	FullPacket []byte
}

// ParseIPv4Packet parses an IPv4 packet
func ParseIPv4Packet(data []byte) (*IPPacket, error) {
	if len(data) < IPv4HeaderMinLen {
		return nil, fmt.Errorf("packet too short: %d bytes", len(data))
	}

	packet := &IPPacket{
		FullPacket: data,
	}

	// Parse IP header
	packet.Version = data[0] >> 4
	if packet.Version != 4 {
		return nil, fmt.Errorf("not an IPv4 packet: version %d", packet.Version)
	}

	// Header length in 32-bit words
	ihl := int(data[0] & 0x0F)
	packet.HeaderLen = ihl * 4

	if len(data) < packet.HeaderLen {
		return nil, fmt.Errorf("packet shorter than header length")
	}

	// Total length
	packet.TotalLen = int(binary.BigEndian.Uint16(data[2:4]))

	// Protocol
	packet.Protocol = data[9]

	// Source and destination IP
	packet.SrcIP = net.IPv4(data[12], data[13], data[14], data[15])
	packet.DstIP = net.IPv4(data[16], data[17], data[18], data[19])

	// Parse transport layer based on protocol
	payload := data[packet.HeaderLen:]

	switch packet.Protocol {
	case ProtocolTCP:
		if len(payload) >= 4 {
			packet.SrcPort = binary.BigEndian.Uint16(payload[0:2])
			packet.DstPort = binary.BigEndian.Uint16(payload[2:4])
		}
	case ProtocolUDP:
		if len(payload) >= 4 {
			packet.SrcPort = binary.BigEndian.Uint16(payload[0:2])
			packet.DstPort = binary.BigEndian.Uint16(payload[2:4])
		}
	}

	packet.Data = payload

	return packet, nil
}

// String returns a string representation of the packet
func (p *IPPacket) String() string {
	proto := "unknown"
	switch p.Protocol {
	case ProtocolICMP:
		proto = "ICMP"
	case ProtocolTCP:
		proto = "TCP"
	case ProtocolUDP:
		proto = "UDP"
	}

	if p.SrcPort != 0 || p.DstPort != 0 {
		return fmt.Sprintf("%s %s:%d -> %s:%d (%d bytes)",
			proto, p.SrcIP, p.SrcPort, p.DstIP, p.DstPort, len(p.FullPacket))
	}

	return fmt.Sprintf("%s %s -> %s (%d bytes)",
		proto, p.SrcIP, p.DstIP, len(p.FullPacket))
}

// IsTCP returns true if the packet is TCP
func (p *IPPacket) IsTCP() bool {
	return p.Protocol == ProtocolTCP
}

// IsUDP returns true if the packet is UDP
func (p *IPPacket) IsUDP() bool {
	return p.Protocol == ProtocolUDP
}

// IsICMP returns true if the packet is ICMP
func (p *IPPacket) IsICMP() bool {
	return p.Protocol == ProtocolICMP
}

// GetProtocolString returns the protocol as a string
func (p *IPPacket) GetProtocolString() string {
	switch p.Protocol {
	case ProtocolICMP:
		return "icmp"
	case ProtocolTCP:
		return "tcp"
	case ProtocolUDP:
		return "udp"
	default:
		return fmt.Sprintf("proto-%d", p.Protocol)
	}
}

// GetDestinationAddress returns the destination address with port
func (p *IPPacket) GetDestinationAddress() string {
	if p.DstPort != 0 {
		return fmt.Sprintf("%s:%d", p.DstIP, p.DstPort)
	}
	return p.DstIP.String()
}

// GetSourceAddress returns the source address with port
func (p *IPPacket) GetSourceAddress() string {
	if p.SrcPort != 0 {
		return fmt.Sprintf("%s:%d", p.SrcIP, p.SrcPort)
	}
	return p.SrcIP.String()
}

// SetSourceIP modifies the source IP address
func (p *IPPacket) SetSourceIP(ip net.IP) {
	copy(p.FullPacket[12:16], ip.To4())
	// Note: This would require recalculating the checksum
}

// SetDestinationIP modifies the destination IP address
func (p *IPPacket) SetDestinationIP(ip net.IP) {
	copy(p.FullPacket[16:20], ip.To4())
	// Note: This would require recalculating the checksum
}

// CalculateChecksum calculates IP header checksum (simplified)
func (p *IPPacket) CalculateChecksum() uint16 {
	// Zero out the checksum field
	p.FullPacket[10] = 0
	p.FullPacket[11] = 0

	var sum uint32

	// Sum all 16-bit words in header
	for i := 0; i < p.HeaderLen; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(p.FullPacket[i : i+2]))
	}

	// Add carries
	for sum > 0xFFFF {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}

	// One's complement
	return ^uint16(sum)
}

// UpdateChecksum updates the IP header checksum
func (p *IPPacket) UpdateChecksum() {
	checksum := p.CalculateChecksum()
	binary.BigEndian.PutUint16(p.FullPacket[10:12], checksum)
}
