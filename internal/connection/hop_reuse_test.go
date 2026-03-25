package connection

import (
	"testing"

	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
)

func TestBuildPartialSignature(t *testing.T) {
	hops := []*tunnel.HopConfig{
		{Host: "t2", HostName: "t2.example.com", Port: 22, User: "user"},
		{Host: "vmr", HostName: "vmr.example.com", Port: 22, User: "user"},
	}

	sig1 := buildPartialSignature(hops[:1])
	expected1 := ConnectionSignature{
		Username:  "user",
		Hostname:  "t2.example.com",
		Port:      22,
		JumpChain: []string{},
	}
	if sig1 != expected1 {
		t.Errorf("Expected %v, got %v", expected1, sig1)
	}

	sig2 := buildPartialSignature(hops[:2])
	expected2 := ConnectionSignature{
		Username:  "user",
		Hostname:  "vmr.example.com",
		Port:      22,
		JumpChain: []string{"t2"},
	}
	if sig2 != expected2 {
		t.Errorf("Expected %v, got %v", expected2, sig2)
	}
}

func TestHopSourceConstants(t *testing.T) {
	if HopCreated != 0 {
		t.Errorf("HopCreated should be 0, got %d", HopCreated)
	}
	if HopReused != 1 {
		t.Errorf("HopReused should be 1, got %d", HopReused)
	}
}

func TestHopInfoStruct(t *testing.T) {
	info := HopInfo{
		Client:   nil,
		Source:   HopCreated,
		PoolHash: "test-hash",
	}

	if info.Source != HopCreated {
		t.Errorf("Expected HopCreated, got %d", info.Source)
	}
	if info.PoolHash != "test-hash" {
		t.Errorf("Expected 'test-hash', got %s", info.PoolHash)
	}
}
