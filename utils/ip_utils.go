package utils

import (
	"fmt"
	"ipam/pkg/logging"
	"net"
	"strings"
	"time"

	"github.com/go-ping/ping"
	"go.uber.org/zap"
)

// GenerateIPsFromCIDR generates all IP addresses from a CIDR block
func GenerateIPsFromCIDR(cidr string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR: %w", err)
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}

	// Remove network and broadcast addresses for IPv4
	if len(ips) > 2 {
		return ips[1 : len(ips)-1], nil
	}
	return ips, nil
}

// example: "192.168.1.0/24" -> "/24"
func GetPrefixString(cidr string) (string, error) {
	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", err
	}

	ones, _ := ipnet.Mask.Size()
	return fmt.Sprintf("/%d", ones), nil
}

// example: "192.168.1.0/24" -> "24"
func GetPrefixAsString(cidr string) (string, error) {
	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", err
	}

	ones, _ := ipnet.Mask.Size()
	return fmt.Sprintf("%d", ones), nil
}

// inc increments an IP address
func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// ParseExcludedIPs parses excluded IPs from string format
// Supports: "192.168.1.1,192.168.1.2" or "192.168.1.1-192.168.1.10" or combination
func ParseExcludedIPs(excludedIPs string) map[string]bool {
	excludedSet := make(map[string]bool)
	if excludedIPs == "" {
		return excludedSet
	}

	// Split by comma
	parts := strings.Split(excludedIPs, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Check if it's a range
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) == 2 {
				startIP := net.ParseIP(strings.TrimSpace(rangeParts[0]))
				endIP := net.ParseIP(strings.TrimSpace(rangeParts[1]))
				if startIP != nil && endIP != nil {
					// Add all IPs in range
					currentIP := make(net.IP, len(startIP))
					copy(currentIP, startIP)
					for !currentIP.Equal(endIP) {
						excludedSet[currentIP.String()] = true
						inc(currentIP)
					}
					excludedSet[endIP.String()] = true
				}
			}
		} else {
			// Single IP
			if net.ParseIP(part) != nil {
				excludedSet[part] = true
			}
		}
	}

	return excludedSet
}

// PingIP checks if an IP is reachable using ICMP ping
// Supports formats: "192.168.1.1" and "192.168.1.1/24"
func PingIP(ip string) bool {
	logging.Debug("PingIP called", zap.String("ip", ip))

	// Delete subnet mask (e.g., /24)
	if idx := strings.Index(ip, "/"); idx != -1 {
		ip = ip[:idx]
		logging.Debug("Removed subnet mask", zap.String("ip", ip))
	}

	// Create pinger
	pinger, err := ping.NewPinger(ip)
	if err != nil {
		logging.Debug("Failed to create pinger", zap.String("ip", ip), zap.Error(err))
		return false
	}

	// Set options
	pinger.Count = 1
	pinger.Timeout = 1 * time.Second
	pinger.SetPrivileged(true)

	// Run ping
	err = pinger.Run()
	if err != nil {
		logging.Debug("Ping failed", zap.String("ip", ip), zap.Error(err))
		return false
	}

	// Get statistics
	stats := pinger.Statistics()
	if stats.PacketsRecv > 0 {
		logging.Debug("Ping succeeded", zap.String("ip", ip), zap.Int("packets_recv", stats.PacketsRecv))
		return true
	}

	logging.Debug("Ping failed - no packets received", zap.String("ip", ip))
	return false
}
