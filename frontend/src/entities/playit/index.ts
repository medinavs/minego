import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export interface PlayitStatus {
  installed: boolean;
  authed: boolean;
  running: boolean;
}

export function usePlayitStatus(enabled: boolean) {
  return useQuery({
    queryKey: ["playit"],
    queryFn: () => call<PlayitStatus>("PlayitStatus"),
    enabled,
    refetchInterval: 5000,
  });
}

export function usePlayitAddress(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["playit-addr", serverID],
    queryFn: () => call<string>("PlayitAddress", serverID),
    enabled,
  });
}

export function usePlayitActions() {
  const qc = useQueryClient();
  const onSuccess = () => qc.invalidateQueries({ queryKey: ["playit"] });
  return {
    connect: useMutation({ mutationFn: () => call<string>("PlayitConnect") }),
    enable: useMutation({
      mutationFn: (serverID: string) => call<string>("PlayitEnable", serverID),
      onSuccess: (_d, serverID) => {
        onSuccess();
        qc.invalidateQueries({ queryKey: ["playit-addr", serverID] });
      },
    }),
    stop: useMutation({ mutationFn: () => call("PlayitStop"), onSuccess }),
  };
}
