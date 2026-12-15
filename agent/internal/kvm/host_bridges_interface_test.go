package kvm

import (
	"strings"
	"testing"
)

func TestDomainInterfaceUpdateForSourceHostOVSBridge(t *testing.T) {
	bridges := map[string]HostBridge{
		"vlan20": {Name: "vlan20", Type: "openvswitch", State: "up"},
	}
	update := domainInterfaceUpdateForSource("network", "vlan20", nil, bridges)
	if update.Type != "bridge" || update.SourceAttr != "bridge" || update.Source != "vlan20" {
		t.Fatalf("unexpected update: %#v", update)
	}
	if update.VirtualPort != "openvswitch" {
		t.Fatalf("expected openvswitch virtualport, got %#v", update)
	}
}

func TestDomainInterfaceUpdateForSourceHostLinuxBridge(t *testing.T) {
	bridges := map[string]HostBridge{
		"br0": {Name: "br0", Type: "linux-bridge", State: "up"},
	}
	update := domainInterfaceUpdateForSource("network", "br0", nil, bridges)
	if update.Type != "bridge" || update.Source != "br0" || update.VirtualPort != "" {
		t.Fatalf("unexpected update: %#v", update)
	}
}

func TestCreateNetworkArgUsesHostOVSBridge(t *testing.T) {
	got := createNetworkArg("vlan20", "virtio", nil, map[string]HostBridge{
		"vlan20": {Name: "vlan20", Type: "openvswitch", State: "up"},
	})
	want := "bridge=vlan20,virtualport_type=openvswitch,model=virtio"
	if got != want {
		t.Fatalf("unexpected network arg: want %q, got %q", want, got)
	}
}

func TestUpdateDomainDeviceXMLAddsVirtualPortForOVSBridge(t *testing.T) {
	input := `<domain><devices><interface type="network"><mac address="52:54:00:84:48:e5"/><source network="default"/><model type="virtio"/></interface></devices></domain>`
	updates := map[string]domainInterfaceSourceUpdate{
		"52:54:00:84:48:e5": {Type: "bridge", SourceAttr: "bridge", Source: "vlan20", VirtualPort: "openvswitch"},
	}
	got, err := updateDomainDeviceXML(input, updates, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `type="bridge"`) || !strings.Contains(got, `bridge="vlan20"`) {
		t.Fatalf("expected bridge source in xml: %s", got)
	}
	if !strings.Contains(got, `<virtualport type="openvswitch">`) {
		t.Fatalf("expected openvswitch virtualport in xml: %s", got)
	}
	if strings.Index(got, "</source>") > strings.Index(got, "<virtualport") {
		t.Fatalf("virtualport must follow </source>, not nest inside it: %s", got)
	}
}

func TestUpdateDomainDeviceXMLRemovesStaleVirtualPortOnNetwork(t *testing.T) {
	input := `<domain><devices><interface type="bridge"><mac address="52:54:00:84:48:e5"/><source bridge="vlan20"/><virtualport type="openvswitch"/><model type="virtio"/></interface></devices></domain>`
	updates := map[string]domainInterfaceSourceUpdate{
		"52:54:00:84:48:e5": {Type: "network", SourceAttr: "network", Source: "default"},
	}
	got, err := updateDomainDeviceXML(input, updates, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "virtualport") {
		t.Fatalf("expected stale virtualport removed: %s", got)
	}
	if !strings.Contains(got, `network="default"`) {
		t.Fatalf("expected network source in xml: %s", got)
	}
}
