import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export function usePlayers(serverID: string, enabled: boolean) {
  return useQuery({
    queryKey: ["players", serverID],
    queryFn: async () => {
      const [online, whitelist, ops] = await Promise.all([
        call<string[]>("OnlinePlayers", serverID),
        call<string[]>("GetWhitelist", serverID),
        call<string[]>("GetOps", serverID),
      ]);
      return { online: online ?? [], whitelist: whitelist ?? [], ops: ops ?? [] };
    },
    enabled,
    refetchInterval: 3000,
  });
}

export function usePlayerActions(serverID: string) {
  const qc = useQueryClient();
  const refresh = () =>
    setTimeout(() => qc.invalidateQueries({ queryKey: ["players", serverID] }), 400);
  const action = (method: string) =>
    useMutation({ mutationFn: (name: string) => call(method, serverID, name), onSuccess: refresh });

  return {
    kick: action("KickPlayer"),
    ban: action("BanPlayer"),
    op: action("OpPlayer"),
    deop: action("DeopPlayer"),
    kill: action("KillPlayer"),
    heal: action("HealPlayer"),
    feed: action("FeedPlayer"),
    starve: action("StarvePlayer"),
    whitelistAdd: action("WhitelistAdd"),
    whitelistRemove: action("WhitelistRemove"),
    teleport: useMutation({
      mutationFn: (v: { name: string; x: string; y: string; z: string }) =>
        call("TeleportPlayer", serverID, v.name, v.x, v.y, v.z),
    }),
  };
}
