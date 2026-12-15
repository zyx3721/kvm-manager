import type { HostBridge, NetworkPool } from '../../lib/api';

export type NetworkSourceOption = {
  value: string;
  label: string;
  tooltip: string;
};

// Network source choices for VM interfaces: libvirt network pools plus
// host bridges managed outside libvirt (the usual Open vSwitch wiring),
// which never appear as libvirt networks. A bridge already represented
// by a pool (same name, or the pool forwards to it) is not repeated.
export function networkSourceOptions(
  pools: NetworkPool[],
  bridges: HostBridge[]
): NetworkSourceOption[] {
  const options: NetworkSourceOption[] = pools.map(pool => ({
    value: pool.name,
    label: pool.name,
    tooltip: [pool.bridge || '-', pool.forward || 'isolated'].join(' · '),
  }));
  for (const bridge of bridges) {
    const represented = pools.some(
      pool => pool.name === bridge.name || pool.bridge === bridge.name
    );
    if (represented) continue;
    const kind = bridge.type === 'openvswitch' ? 'OVS 桥' : 'Linux 桥';
    options.push({
      value: bridge.name,
      label: `${bridge.name}（${kind}）`,
      tooltip: [kind, bridge.state || 'unknown'].join(' · '),
    });
  }
  return options;
}
