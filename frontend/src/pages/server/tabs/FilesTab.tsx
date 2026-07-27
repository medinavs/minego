import { useState } from "react";
import { toast } from "sonner";
import { File, Folder, FilePlus, FolderPlus, Upload, RotateCw, Download, Pencil, Trash2 } from "lucide-react";
import type { ServerView } from "@/entities/server";
import { useFiles, useFileActions } from "@/entities/files";
import { Button } from "@/shared/ui/button";
import { PromptButton } from "@/shared/ui/confirm";
import { Empty } from "@/shared/ui/misc";
import { fmtBytes } from "@/shared/lib/utils";

const onError = (e: unknown) => toast.error(String(e));

export function FilesTab({ v }: { v: ServerView }) {
  const [path, setPath] = useState("");
  const [editing, setEditing] = useState<{ rel: string; content: string } | null>(null);
  const { data = [], refetch } = useFiles(v.ID, path, true);
  const a = useFileActions(v.ID);

  const join = (name: string) => (path ? path + "/" : "") + name;
  const crumbs = path ? path.split("/") : [];

  async function openEntry(e: { isDir: boolean; path: string }) {
    if (e.isDir) {
      setPath(e.path);
      setEditing(null);
    } else {
      try {
        setEditing({ rel: e.path, content: await a.read(e.path) });
      } catch (err) {
        onError(err);
      }
    }
  }

  return (
    <div>
      <div className="mb-3.5 flex flex-wrap items-center gap-2">
        <div className="font-mono text-[13px] text-muted-foreground">
          <button className="text-primary hover:underline" onClick={() => setPath("")}>
            root
          </button>
          {crumbs.map((c, i) => (
            <span key={i}>
              {" / "}
              <button className="text-primary hover:underline" onClick={() => setPath(crumbs.slice(0, i + 1).join("/"))}>
                {c}
              </button>
            </span>
          ))}
        </div>
        <div className="flex-1" />
        <PromptButton size="sm" variant="secondary" title="New file" label="File name" placeholder="config.yml" confirmText="Create" onSubmit={(n) => a.createFile.mutate(join(n), { onError })}>
          <FilePlus /> File
        </PromptButton>
        <PromptButton size="sm" variant="secondary" title="New folder" label="Folder name" placeholder="config" confirmText="Create" onSubmit={(n) => a.createFolder.mutate(join(n), { onError })}>
          <FolderPlus /> Folder
        </PromptButton>
        <Button size="sm" variant="secondary" onClick={() => a.upload.mutate(path, { onSuccess: (p) => p && toast.success("Uploaded"), onError })}>
          <Upload /> Upload
        </Button>
        <Button size="sm" variant="secondary" onClick={() => refetch()}>
          <RotateCw />
        </Button>
      </div>

      <div className="glass overflow-hidden rounded-lg">
        {data.length === 0 ? (
          <div className="p-8 text-center text-sm text-muted-foreground">Empty folder.</div>
        ) : (
          data.map((e) => (
            <div key={e.path} className="group flex items-center gap-2.5 border-b border-border px-4 py-2.5 text-sm last:border-none hover:bg-white/[0.05]">
              <button className="flex flex-1 items-center gap-2.5 text-left" onClick={() => openEntry(e)}>
                {e.isDir ? <Folder className="size-4 text-primary" /> : <File className="size-4 text-muted-foreground" />}
                <span>{e.name}</span>
              </button>
              {!e.isDir && <span className="text-xs text-muted-foreground">{fmtBytes(e.size)}</span>}
              <div className="flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                <PromptButton size="icon" variant="ghost" title="Rename" label="New name" defaultValue={e.name} onSubmit={(n) => a.rename.mutate({ rel: e.path, name: n }, { onError })}>
                  <Pencil className="size-3.5" />
                </PromptButton>
                {!e.isDir && (
                  <Button size="icon" variant="ghost" onClick={() => a.download.mutate(e.path, { onError })}>
                    <Download className="size-3.5" />
                  </Button>
                )}
                <Button size="icon" variant="ghost" className="hover:text-brand-red" onClick={() => a.remove.mutate(e.path, { onError })}>
                  <Trash2 className="size-3.5" />
                </Button>
              </div>
            </div>
          ))
        )}
      </div>

      {editing && (
        <div className="mt-4">
          <div className="mb-2 flex items-center gap-2 font-mono text-sm">
            <span>{editing.rel}</span>
            <div className="flex-1" />
            <Button
              size="sm"
              variant="default"
              onClick={() => a.save.mutate({ rel: editing.rel, content: editing.content }, { onSuccess: () => toast.success("Saved"), onError })}
            >
              Save
            </Button>
            <Button size="sm" variant="ghost" onClick={() => setEditing(null)}>
              Close
            </Button>
          </div>
          <textarea
            spellCheck={false}
            value={editing.content}
            onChange={(e) => setEditing({ ...editing, content: e.target.value })}
            className="h-[calc(100vh-460px)] min-h-60 w-full select-text resize-y rounded-lg border border-border bg-black/55 p-3 font-mono text-[13px] text-[#cfd3dc] focus:border-primary focus:outline-none"
          />
        </div>
      )}
    </div>
  );
}
