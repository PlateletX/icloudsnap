package main

import "testing"

func TestIsHotspotGateway(t *testing.T) {
	cases := []struct {
		gw   string
		want bool
	}{
		{"172.20.10.1", true},
		{"172.20.10.14", true},
		{"192.168.43.1", true},
		{"192.168.42.1", true},
		{"192.168.137.1", true},
		{"192.168.100.2", false},
		{"192.168.1.1", false},
		{"not-an-ip", false},
		{"", false},
	}
	for _, c := range cases {
		got, _ := isHotspotGateway(c.gw)
		if got != c.want {
			t.Errorf("isHotspotGateway(%q) = %v, want %v", c.gw, got, c.want)
		}
	}
}
