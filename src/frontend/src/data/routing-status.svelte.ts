import { fetcher } from "../utils/fetcher";
import { defaultHealthCheck, type HealthCheck } from "./health-check";

export type InterfaceCheck = {
  interface: string;
  healthy: boolean;
  checked: boolean;
  method: "link" | "tcp" | "pending";
  detail: string;
  latency_ms?: number;
  checked_at?: string;
};

export type GroupRoutingStatus = {
  id: string;
  enabled: boolean;
  primary_interface: string;
  active_interface: string;
  selected_interface: string;
  applied: boolean;
  check_target?: string;
  failover: boolean;
  interfaces: InterfaceCheck[];
};

export const routingStatus = $state({
  groups: [] as GroupRoutingStatus[],
  healthCheck: { ...defaultHealthCheck },
  loaded: false,
});

let healthCheckRevision = 0;

export async function fetchRoutingStatus() {
  const revision = healthCheckRevision;
  const response = await fetcher.get<{ groups: GroupRoutingStatus[]; health_check?: HealthCheck }>("/system/routing-status");
  routingStatus.groups = response.groups ?? [];
  if (revision === healthCheckRevision && response.health_check) {
    routingStatus.healthCheck = response.health_check;
  }
  routingStatus.loaded = true;
}

export async function loadHealthCheck() {
  const config = await fetcher.get<HealthCheck>("/system/health-check");
  routingStatus.healthCheck = config;
  return config;
}

export async function saveHealthCheck(config: HealthCheck) {
  const saved = await fetcher.put<HealthCheck>("/system/health-check?save=true", config);
  healthCheckRevision++;
  routingStatus.healthCheck = saved;
  return saved;
}
