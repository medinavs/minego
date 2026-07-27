import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export interface BackupInfo {
  name: string;
  size: number;
  time: string;
}
export interface Schedule {
  id: number;
  serverID: string;
  cron: string;
  action: string;
  command: string;
  enabled: boolean;
}
export interface Metrics {
  state: string;
  cpuPercent: number;
  ramMB: number;
  threads: number;
  uptimeSec: number;
}
export interface Diagnosis {
  cause: string;
  suggestion: string;
  evidence: string;
}

/* Backups */
export function useBackups(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["backups", serverID],
    queryFn: () => call<BackupInfo[]>("ListBackups", serverID),
    enabled,
  });
}
export function useBackupActions(serverID: string) {
  const qc = useQueryClient();
  const onSuccess = () => qc.invalidateQueries({ queryKey: ["backups", serverID] });
  return {
    create: useMutation({ mutationFn: () => call("CreateBackup", serverID), onSuccess }),
    restore: useMutation({ mutationFn: (name: string) => call("RestoreBackup", serverID, name) }),
    remove: useMutation({ mutationFn: (name: string) => call("DeleteBackup", serverID, name), onSuccess }),
  };
}

/* Schedules */
export function useSchedules(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["schedules", serverID],
    queryFn: () => call<Schedule[]>("ListSchedules", serverID),
    enabled,
  });
}
export function useScheduleActions(serverID: string) {
  const qc = useQueryClient();
  const onSuccess = () => qc.invalidateQueries({ queryKey: ["schedules", serverID] });
  return {
    add: useMutation({ mutationFn: (s: Omit<Schedule, "id">) => call("AddSchedule", s), onSuccess }),
    remove: useMutation({ mutationFn: (id: number) => call("DeleteSchedule", id), onSuccess }),
  };
}

/* Metrics */
export function useMetrics(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["metrics", serverID],
    queryFn: () => call<Metrics>("ServerMetrics", serverID),
    enabled,
    refetchInterval: 2500,
  });
}
export function useMetricsHistory(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["metrics-history", serverID],
    queryFn: () => call<Metrics[]>("MetricsHistory", serverID),
    enabled,
    refetchInterval: 2500,
  });
}
