import { toast } from "sonner";
import { Upload } from "lucide-react";
import type { ServerView } from "@/entities/server";
import { useWorlds, useWorldActions } from "@/entities/files";
import { Button } from "@/shared/ui/button";
import { ConfirmButton, PromptButton } from "@/shared/ui/confirm";
import { Empty } from "@/shared/ui/misc";

const onError = (e: unknown) => toast.error(String(e));

export function WorldsTab({ v }: { v: ServerView }) {
  const { data = [] } = useWorlds(v.ID, true);
  const a = useWorldActions(v.ID);
  return (
    <div>
      <div className="mb-4 flex items-center gap-2">
        <b className="text-sm">Worlds</b>
        <div className="flex-1" />
        <Button variant="secondary" onClick={() => a.importWorld.mutate(undefined, { onSuccess: () => toast.success("World imported"), onError })}>
          <Upload /> Import .zip
        </Button>
      </div>
      {data.length === 0 ? (
        <Empty>No worlds yet. Start the server to generate one, or import a .zip.</Empty>
      ) : (
        <div className="flex flex-col gap-2.5">
          {data.map((w) => (
            <div key={w} className="glass flex items-center gap-3 rounded-lg px-4 py-3">
              <span className="font-mono font-medium">🌍 {w}</span>
              <div className="flex-1" />
              <Button size="sm" variant="secondary" onClick={() => a.exportWorld.mutate(w, { onError })}>
                Export
              </Button>
              <PromptButton
                size="sm"
                variant="secondary"
                title="Duplicate world"
                label="New world name"
                defaultValue={`${w}-copy`}
                confirmText="Duplicate"
                onSubmit={(newName) => a.duplicate.mutate({ name: w, newName }, { onError })}
              >
                Duplicate
              </PromptButton>
              <ConfirmButton size="sm" variant="secondary" title="Reset world" description={`Reset “${w}”? It regenerates on next start.`} danger confirmText="Reset" onConfirm={() => a.reset.mutate(w, { onError })}>
                Reset
              </ConfirmButton>
              <ConfirmButton size="sm" variant="destructive" title="Delete world" description={`Delete “${w}”? This cannot be undone.`} danger confirmText="Delete" onConfirm={() => a.remove.mutate(w, { onError })}>
                Delete
              </ConfirmButton>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
