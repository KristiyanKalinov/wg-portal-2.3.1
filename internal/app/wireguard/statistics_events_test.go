package wireguard

import (
	"testing"

	"github.com/h44z/wg-portal/internal/domain"
)

func TestStatisticsCollector_classifyDisconnectReason(t *testing.T) {
	c := &StatisticsCollector{}
	tests := []struct {
		name           string
		previous       string
		current        string
		endpointChange bool
		rapidSwitch    bool
		want           string
	}{
		{"rapid switch wins", "1.1.1.1:1", "2.2.2.2:2", true, true, domain.PeerDisconnectReasonRapidEndpoint},
		{"endpoint change flag", "", "2.2.2.2:2", true, false, domain.PeerDisconnectReasonEndpointRoam},
		{"different endpoints", "1.1.1.1:1", "2.2.2.2:2", false, false, domain.PeerDisconnectReasonEndpointRoam},
		{"same endpoint", "1.1.1.1:1", "1.1.1.1:1", false, false, domain.PeerDisconnectReasonTimeout},
		{"missing endpoints", "", "", false, false, domain.PeerDisconnectReasonTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.classifyDisconnectReason(tt.previous, tt.current, tt.endpointChange, tt.rapidSwitch)
			if got != tt.want {
				t.Fatalf("classifyDisconnectReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatisticsCollector_isMassDisconnect(t *testing.T) {
	c := &StatisticsCollector{}
	tests := []struct {
		name   string
		before int
		now    int
		want   bool
	}{
		{"single disconnect", 10, 1, false},
		{"two of ten", 10, 2, false},
		{"three of ten", 10, 3, true},
		{"four of ten", 10, 4, true},
		{"no known baseline", 0, 2, true},
		{"no known baseline single", 0, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.isMassDisconnect(tt.before, tt.now); got != tt.want {
				t.Fatalf("isMassDisconnect(%d, %d) = %v, want %v", tt.before, tt.now, got, tt.want)
			}
		})
	}
}
