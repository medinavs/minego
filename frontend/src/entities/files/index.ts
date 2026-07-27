import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call } from "@/shared/lib/wails";

export interface Entry {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  modTime: string;
}
export interface Prop {
  key: string;
  value: string;
}

export function useFiles(serverID: string, rel: string, enabled: boolean) {
  return useQuery({
    queryKey: ["files", serverID, rel],
    queryFn: () => call<Entry[]>("ListFiles", serverID, rel),
    enabled,
  });
}

export function useFileActions(serverID: string) {
  const qc = useQueryClient();
  const refresh = () => qc.invalidateQueries({ queryKey: ["files", serverID] });
  return {
    read: (rel: string) => call<string>("ReadFile", serverID, rel),
    save: useMutation({ mutationFn: (v: { rel: string; content: string }) => call("SaveFile", serverID, v.rel, v.content) }),
    createFile: useMutation({ mutationFn: (rel: string) => call("CreateFile", serverID, rel), onSuccess: refresh }),
    createFolder: useMutation({ mutationFn: (rel: string) => call("CreateFolder", serverID, rel), onSuccess: refresh }),
    remove: useMutation({ mutationFn: (rel: string) => call("DeletePath", serverID, rel), onSuccess: refresh }),
    rename: useMutation({ mutationFn: (v: { rel: string; name: string }) => call("RenamePath", serverID, v.rel, v.name), onSuccess: refresh }),
    upload: useMutation({ mutationFn: (relDir: string) => call<string>("UploadFile", serverID, relDir), onSuccess: refresh }),
    download: useMutation({ mutationFn: (rel: string) => call("DownloadFile", serverID, rel) }),
  };
}

export function useProperties(serverID: string, enabled: boolean) {
  return useQuery({ queryKey: ["props", serverID], queryFn: () => call<Prop[]>("GetProperties", serverID), enabled });
}
export function useSaveProperties(serverID: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (props: Prop[]) => call("SetProperties", serverID, props),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["props", serverID] }),
  });
}

export function useWorlds(serverID: string, enabled: boolean) {
  return useQuery({ queryKey: ["worlds", serverID], queryFn: () => call<string[]>("ListWorlds", serverID), enabled });
}
export function useWorldActions(serverID: string) {
  const qc = useQueryClient();
  const onSuccess = () => qc.invalidateQueries({ queryKey: ["worlds", serverID] });
  return {
    remove: useMutation({ mutationFn: (name: string) => call("DeleteWorld", serverID, name), onSuccess }),
    reset: useMutation({ mutationFn: (name: string) => call("ResetWorld", serverID, name), onSuccess }),
    duplicate: useMutation({ mutationFn: (v: { name: string; newName: string }) => call("DuplicateWorld", serverID, v.name, v.newName), onSuccess }),
    importWorld: useMutation({ mutationFn: () => call("ImportWorld", serverID), onSuccess }),
    exportWorld: useMutation({ mutationFn: (name: string) => call("ExportWorld", serverID, name) }),
  };
}
