import type { Group } from "../types";

export type HealthCheck = {
  interface: string;
  fallback_interfaces: string[] | null;
  target: string;
  interval: number;
  timeout: number;
};

export const defaultHealthCheck: HealthCheck = {
  interface: "",
  fallback_interfaces: [],
  target: "1.1.1.1:443",
  interval: 5,
  timeout: 1.5,
};

export function usesGlobalCheck(group: Group): boolean {
  return group.check_mode === "global";
}

export function effectiveHealthCheck(group: Group, global: HealthCheck): HealthCheck {
  if (usesGlobalCheck(group)) return global;
  return {
    interface: group.interface,
    fallback_interfaces: group.fallback_interfaces ?? [],
    target: group.check_target ?? "",
    interval: group.check_interval || defaultHealthCheck.interval,
    timeout: group.check_timeout || defaultHealthCheck.timeout,
  };
}

export function setGlobalCheck(group: Group, enabled: boolean, global: HealthCheck) {
  if (enabled === usesGlobalCheck(group)) return;
  if (!enabled) {
    if (global.interface) {
      group.interface = global.interface;
      group.fallback_interfaces = [...(global.fallback_interfaces ?? [])];
    }
    group.check_target = global.target;
    group.check_interval = global.interval;
    group.check_timeout = global.timeout;
  } else {
    delete group.check_target;
    delete group.check_interval;
    delete group.check_timeout;
  }
  group.check_mode = enabled ? "global" : "custom";
}

export function effectivePrimary(group: Group, global: HealthCheck): string {
  return usesGlobalCheck(group) && global.interface ? global.interface : group.interface;
}

export function effectiveBackups(group: Group, global: HealthCheck): string[] {
  return usesGlobalCheck(group) && global.interface ? global.fallback_interfaces ?? [] : group.fallback_interfaces ?? [];
}
