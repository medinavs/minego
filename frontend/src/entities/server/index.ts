import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export interface ProcessStatus {
  State: string;
  PID: number;
  StartedAt: string;
  ExitCode: number;
  ExitErr: string;
}
export interface Server {
  ID: string;
  Name: string;
  Dir: string;
  Type: string;
  MCVersion: string;
  MemoryMB: number;
  JavaPath: string;
  JarName: string;
  LaunchArgs: string[] | null;
  CreatedAt: string;
}
export interface ServerView extends Server {
  Status: ProcessStatus;
}
export interface CreateReq {
  name: string;
  type: string;
  mcVersion: string;
  memoryMB: number;
}

export const serverKeys = { all: ["servers"] as const };

export function useServers() {
  return useQuery({
    queryKey: serverKeys.all,
    queryFn: () => call<ServerView[]>("ListServers"),
    refetchInterval: 2500,
  });
}

export function isRunning(v?: ServerView) {
  return v?.Status.State === "running" || v?.Status.State === "starting";
}

/** All server lifecycle mutations, sharing a single cache-invalidation. */
export function useServerActions() {
  const qc = useQueryClient();
  const onSuccess = () => qc.invalidateQueries({ queryKey: serverKeys.all });
  return {
    create: useMutation({ mutationFn: (req: CreateReq) => call<Server>("CreateServer", req), onSuccess }),
    importServer: useMutation({ mutationFn: () => call<Server>("ImportServer"), onSuccess }),
    exportServer: useMutation({ mutationFn: (id: string) => call("ExportServer", id) }),
    start: useMutation({ mutationFn: (id: string) => call("StartServer", id), onSuccess }),
    stop: useMutation({ mutationFn: (id: string) => call("StopServer", id), onSuccess }),
    restart: useMutation({ mutationFn: (id: string) => call("RestartServer", id), onSuccess }),
    kill: useMutation({ mutationFn: (id: string) => call("KillServer", id), onSuccess }),
    update: useMutation({ mutationFn: (id: string) => call("UpdateServer", id), onSuccess }),
    remove: useMutation({ mutationFn: (id: string) => call("DeleteServer", id), onSuccess }),
    rename: useMutation({
      mutationFn: (v: { id: string; name: string }) => call("RenameServer", v.id, v.name),
      onSuccess,
    }),
    duplicate: useMutation({
      mutationFn: (v: { id: string; name: string }) => call<Server>("DuplicateServer", v.id, v.name),
      onSuccess,
    }),
    send: useMutation({ mutationFn: (v: { id: string; cmd: string }) => call("SendCommand", v.id, v.cmd) }),
  };
}
