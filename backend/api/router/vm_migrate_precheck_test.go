package router

import (
	"testing"

	"kvm-manager/backend/pkg/agent"
)

func TestValidateMigrationNetworkPoolsBridgeInterfaceMatchesHostOVSBridge(t *testing.T) {
	interfaces := []agent.VMConfigInterface{
		{Name: "vnet0", Type: "bridge", Source: "vlan20", Model: "virtio"},
	}
	// Target host has the OVS bridge but no libvirt network for it.
	bridges := []agent.HostBridge{
		{Name: "vlan20", Type: "openvswitch", State: "up"},
	}
	if err := validateMigrationNetworkPools(interfaces, nil, bridges); err != nil {
		t.Fatalf("expected precheck to pass with host OVS bridge, got %v", err)
	}
}

func TestValidateMigrationNetworkPoolsBridgeInterfaceMissingOnTarget(t *testing.T) {
	interfaces := []agent.VMConfigInterface{
		{Name: "vnet0", Type: "bridge", Source: "vlan20", Model: "virtio"},
	}
	bridges := []agent.HostBridge{
		{Name: "br0", Type: "openvswitch", State: "up"},
	}
	if err := validateMigrationNetworkPools(interfaces, nil, bridges); err == nil {
		t.Fatal("expected precheck to fail when target lacks the bridge")
	}
}

func TestValidateMigrationNetworkPoolsBridgeInterfaceDownOnTarget(t *testing.T) {
	interfaces := []agent.VMConfigInterface{
		{Name: "vnet0", Type: "bridge", Source: "vlan20", Model: "virtio"},
	}
	bridges := []agent.HostBridge{
		{Name: "vlan20", Type: "openvswitch", State: "down"},
	}
	if err := validateMigrationNetworkPools(interfaces, nil, bridges); err == nil {
		t.Fatal("expected precheck to fail when target bridge is down")
	}
}

func TestValidateMigrationNetworkPoolsNetworkInterfaceStillMatchesLibvirtNetwork(t *testing.T) {
	interfaces := []agent.VMConfigInterface{
		{Name: "vnet0", Type: "network", Source: "default", Model: "virtio"},
	}
	pools := []agent.NetworkPool{
		{Name: "default", State: "yes", Bridge: "virbr0"},
	}
	if err := validateMigrationNetworkPools(interfaces, pools, nil); err != nil {
		t.Fatalf("expected precheck to pass with libvirt network, got %v", err)
	}
}

func TestValidateMigrationNetworkPoolsBridgeInterfaceMatchesLibvirtNetworkBridge(t *testing.T) {
	interfaces := []agent.VMConfigInterface{
		{Name: "vnet0", Type: "bridge", Source: "vlan20", Model: "virtio"},
	}
	pools := []agent.NetworkPool{
		{Name: "vlan20", State: "yes", Bridge: "vlan20", OpenVSwitch: true},
	}
	if err := validateMigrationNetworkPools(interfaces, pools, nil); err != nil {
		t.Fatalf("expected precheck to pass with libvirt network wrapping the bridge, got %v", err)
	}
}
