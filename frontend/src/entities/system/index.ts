import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export interface JavaInstall {
  Path: string;
  Major: number;
  Version: string;
  Source: string;
}
export interface SysInfo {
  cpuModel: string;
  cpuCores: number;
  ramTotalMB: number;
  ramUsedMB: number;
  diskTotalMB: number;
  diskFreeMB: number;
  dataDir: string;
  java: JavaInstall[] | null;
}
export interface VersionInfo {
  ID: string;
  Type: string;
  ReleaseTime: string;
}
export type Settings = Record<string, string>;

export function useSystemInfo() {
  return useQuery({ queryKey: ["system"], queryFn: () => call<SysInfo>("SystemInfo"), refetchInterval: 4000 });
}

export function useVersions() {
  return useQuery({ queryKey: ["versions"], queryFn: () => call<VersionInfo[]>("ListVersions"), staleTime: Infinity });
}

export function useSettings() {
  return useQuery({ queryKey: ["settings"], queryFn: () => call<Settings>("GetSettings") });
}

export function useSetSetting() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (v: { key: string; value: string }) => call("SetSetting", v.key, v.value),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["settings"] }),
  });
}
