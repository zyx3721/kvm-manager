package kvm

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListHostBridges enumerates bridge devices that exist on the host itself,
// whether or not they are also defined as libvirt networks. Open vSwitch
// bridges managed outside libvirt (NetworkManager, ovs-vsctl) only show up
// here; ListNetworkPools cannot see them. Migration precheck relies on this
// list for interfaces attached directly to a bridge (type='bridge').
func (p *VirshProvider) ListHostBridges() ([]HostBridge, error) {
	ovsNames := []string{}
	if out, err := p.output("ovs-vsctl", "list-br"); err == nil {
		ovsNames = parseOVSBridgeNames(out)
	}
	// A missing ovs-vsctl or a stopped ovsdb is not an error: the host may
	// simply not run Open vSwitch. Linux bridges are still reported.
	linuxBridges := scanLinuxBridges("/sys/class/net")
	states := make(map[string]string, len(ovsNames))
	for _, name := range ovsNames {
		states[name] = interfaceOperState("/sys/class/net", name)
	}
	return mergeHostBridges(ovsNames, linuxBridges, states), nil
}

func parseOVSBridgeNames(output string) []string {
	names := []string{}
	for _, line := range strings.Split(output, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

// scanLinuxBridges returns interfaces under sysNetRoot that carry a bridge
// directory, which is how the kernel exposes Linux bridge devices. Open
// vSwitch bridges do not have one, so they never appear here.
func scanLinuxBridges(sysNetRoot string) []HostBridge {
	entries, err := os.ReadDir(sysNetRoot)
	if err != nil {
		return nil
	}
	bridges := []HostBridge{}
	for _, entry := range entries {
		name := entry.Name()
		if _, err := os.Stat(filepath.Join(sysNetRoot, name, "bridge")); err != nil {
			continue
		}
		bridges = append(bridges, HostBridge{
			Name:  name,
			Type:  "linux-bridge",
			State: interfaceOperState(sysNetRoot, name),
		})
	}
	return bridges
}

func interfaceOperState(sysNetRoot string, name string) string {
	content, err := os.ReadFile(filepath.Join(sysNetRoot, name, "operstate"))
	if err != nil {
		return "unknown"
	}
	switch strings.ToLower(strings.TrimSpace(string(content))) {
	case "up":
		return "up"
	case "down", "lowerlayerdown", "dormant":
		return "down"
	default:
		// OVS internal interfaces commonly report "unknown" while
		// forwarding normally; callers must not treat it as down.
		return "unknown"
	}
}

// mergeHostBridges combines OVS and Linux bridge sightings into one list.
// A name reported by ovs-vsctl is an Open vSwitch bridge even if a same
// named Linux bridge entry was also seen.
func mergeHostBridges(ovsNames []string, linuxBridges []HostBridge, ovsStates map[string]string) []HostBridge {
	byName := make(map[string]HostBridge, len(ovsNames)+len(linuxBridges))
	for _, bridge := range linuxBridges {
		byName[bridge.Name] = bridge
	}
	for _, name := range ovsNames {
		state := ovsStates[name]
		if state == "" {
			state = "unknown"
		}
		byName[name] = HostBridge{Name: name, Type: "openvswitch", State: state}
	}
	bridges := make([]HostBridge, 0, len(byName))
	for _, bridge := range byName {
		bridges = append(bridges, bridge)
	}
	sort.Slice(bridges, func(i, j int) bool { return bridges[i].Name < bridges[j].Name })
	return bridges
}
