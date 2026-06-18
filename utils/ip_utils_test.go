package utils

import (
	"testing"
)

func TestPingIP(t *testing.T) {
	// Test with localhost (should be reachable)
	result := PingIP("127.0.0.1")
	if !result {
		t.Error("PingIP(127.0.0.1) should return true")
	}

	// Test with a likely unreachable IP
	result = PingIP("192.0.2.1") // TEST-NET-1, reserved for documentation
	if result {
		t.Error("PingIP(192.0.2.1) should return false (reserved IP)")
	}

	t.Log("PingIP test completed")
}
