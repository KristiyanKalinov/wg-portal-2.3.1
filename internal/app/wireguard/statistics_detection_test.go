package wireguard

import (
	"testing"

	"github.com/h44z/wg-portal/internal/domain"
)

func TestEndpointHost(t *testing.T) {
	tests := []struct {
		endpoint string
		want     string
	}{
		{"", ""},
		{"  1.2.3.4:51820  ", "1.2.3.4"},
		{"[2001:db8::1]:51820", "2001:db8::1"},
		{"2001:db8::2", "2001:db8::2"},
		{"[fe80::1%eth0]:51820", "fe80::1"},
		{"vpn.example.com:51820", "vpn.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.endpoint, func(t *testing.T) {
			if got := endpointHost(tt.endpoint); got != tt.want {
				t.Fatalf("endpointHost(%q) = %q, want %q", tt.endpoint, got, tt.want)
			}
		})
	}
}

func TestFindDuplicateEndpointPeers(t *testing.T) {
	endpoints := map[string][]domain.PeerIdentifier{
		"1.2.3.4":       {"peer-a", "peer-b", "peer-a"},
		"5.6.7.8":       {"peer-c"},
		"2001:db8::1":   {"peer-d", "peer-d"},
		"2001:db8::abc": {"peer-e", "peer-f"},
	}
	affected, duplicates := findDuplicateEndpointPeers(endpoints)

	if len(affected) != 4 {
		t.Fatalf("affected peers = %d, want 4", len(affected))
	}
	for _, id := range []domain.PeerIdentifier{"peer-a", "peer-b", "peer-e", "peer-f"} {
		if !affected[id] {
			t.Fatalf("peer %q should be marked as affected", id)
		}
	}
	if affected["peer-c"] || affected["peer-d"] {
		t.Fatal("single peer or duplicate entries of the same peer must not be flagged")
	}
	if got := duplicates["1.2.3.4"]; len(got) != 2 || got[0] != "peer-a" || got[1] != "peer-b" {
		t.Fatalf("duplicates for 1.2.3.4 = %v", got)
	}
	if _, ok := duplicates["2001:db8::abc"]; !ok {
		t.Fatal("IPv6 address with two different peers should be detected")
	}
}
