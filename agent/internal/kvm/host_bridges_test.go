package kvm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOVSBridgeNames(t *testing.T) {
	names := parseOVSBridgeNames("br0\nvlan20\n\n  vlan30  \n")
	if len(names) != 3 || names[0] != "br0" || names[1] != "vlan20" || names[2] != "vlan30" {
		t.Fatalf("unexpected names: %#v", names)
	}
}

func TestMergeHostBridgesOVSWinsOverLinuxBridge(t *testing.T) {
	merged := mergeHostBridges(
		[]string{"vlan20", "br0"},
		[]HostBridge{
			{Name: "vlan20", Type: "linux-bridge", State: "up"},
			{Name: "virbr0", Type: "linux-bridge", State: "up"},
		},
		map[string]string{"br0": "up", "vlan20": "up"},
	)
	byName := map[string]HostBridge{}
	for _, item := range merged {
		byName[item.Name] = item
	}
	if len(merged) != 3 {
		t.Fatalf("expected 3 bridges, got %#v", merged)
	}
	if byName["vlan20"].Type != "openvswitch" {
		t.Fatalf("vlan20 should be openvswitch, got %#v", byName["vlan20"])
	}
	if byName["virbr0"].Type != "linux-bridge" {
		t.Fatalf("virbr0 should stay linux-bridge, got %#v", byName["virbr0"])
	}
	if byName["br0"].State != "up" {
		t.Fatalf("br0 state should come from operstate, got %#v", byName["br0"])
	}
}

func TestScanLinuxBridges(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"vlan20", "eth0"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "vlan20", "bridge"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "vlan20", "operstate"), []byte("up\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bridges := scanLinuxBridges(root)
	if len(bridges) != 1 || bridges[0].Name != "vlan20" || bridges[0].State != "up" {
		t.Fatalf("unexpected bridges: %#v", bridges)
	}
}
