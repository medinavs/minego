import { useMutation } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export type ContentType = "mod" | "modpack" | "plugin" | "resourcepack" | "shader";

export interface Item {
  id: string;
  slug: string;
  title: string;
  author: string;
  description: string;
  downloads: number;
  categories: string[] | null;
  iconURL: string;
  provider: string;
  type: ContentType;
}

export function useBrowse() {
  return useMutation({
    mutationFn: (q: { text: string; type: string; loader: string; mc: string; sort: string }) =>
      call<Item[]>("BrowseContent", q.text, q.type, q.loader, q.mc, q.sort),
  });
}

export function useLookupCurseForge() {
  return useMutation({ mutationFn: (input: string) => call<Item>("LookupCurseForge", input) });
}

export function useInstallModpack() {
  return useMutation({
    mutationFn: (v: { provider: string; id: string; mc: string; name: string }) =>
      call("InstallModpack", v.provider, v.id, v.mc, v.name),
  });
}

export function useInstallContent() {
  return useMutation({
    mutationFn: (v: { serverID: string; provider: string; id: string; type: string }) =>
      call<string[]>("InstallContent", v.serverID, v.provider, v.id, v.type),
  });
}

export function useSearchContent() {
  return useMutation({
    mutationFn: (v: { serverID: string; text: string; type: string }) =>
      call<Item[]>("SearchContent", v.serverID, v.text, v.type),
  });
}
