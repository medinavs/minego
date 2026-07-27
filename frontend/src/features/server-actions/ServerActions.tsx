import { useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { Play, Square, RotateCw, Ban, RefreshCw, Download, Trash2, Pencil, Copy } from "lucide-react";
import { isRunning, useServerActions, type ServerView } from "@/entities/server";
import { Button } from "@/shared/ui/button";
import { ConfirmButton, PromptButton } from "@/shared/ui/confirm";

const onError = (e: unknown) => toast.error(String(e));

export function ServerActions({ v }: { v: ServerView }) {
  const a = useServerActions();
  const navigate = useNavigate();
  const running = isRunning(v);

  return (
    <div className="flex flex-wrap gap-2">
      {running ? (
        <>
          <Button variant="destructive" onClick={() => a.stop.mutate(v.ID, { onError })}>
            <Square /> Stop
          </Button>
          <Button variant="secondary" onClick={() => a.restart.mutate(v.ID, { onError })}>
            <RotateCw /> Restart
          </Button>
          <ConfirmButton
            variant="destructive"
            title="Kill server"
            description="Force-kill the JVM immediately? Unsaved progress may be lost."
            danger
            confirmText="Kill"
            onConfirm={() => a.kill.mutate(v.ID, { onError })}
          >
            <Ban /> Kill
          </ConfirmButton>
        </>
      ) : (
        <>
          <Button variant="default" onClick={() => a.start.mutate(v.ID, { onError })}>
            <Play /> Start
          </Button>
          <Button variant="secondary" onClick={() => a.update.mutate(v.ID, { onError })}>
            <RefreshCw /> Update
          </Button>
          <Button variant="secondary" onClick={() => a.exportServer.mutate(v.ID, { onError })}>
            <Download /> Export
          </Button>
          <ConfirmButton
            variant="destructive"
            title="Delete server"
            description="Delete this server and all its files? This cannot be undone."
            danger
            confirmText="Delete"
            onConfirm={() => a.remove.mutate(v.ID, { onSuccess: () => navigate("/"), onError })}
          >
            <Trash2 /> Delete
          </ConfirmButton>
        </>
      )}
      <PromptButton
        variant="secondary"
        title="Rename server"
        label="Server name"
        defaultValue={v.Name}
        onSubmit={(name) => a.rename.mutate({ id: v.ID, name }, { onError })}
      >
        <Pencil /> Rename
      </PromptButton>
      <PromptButton
        variant="secondary"
        title="Duplicate server"
        label="New instance name"
        defaultValue={`${v.Name} copy`}
        confirmText="Duplicate"
        onSubmit={(name) =>
          a.duplicate.mutate({ id: v.ID, name }, { onSuccess: () => toast.success(`Duplicated as “${name}”`), onError })
        }
      >
        <Copy /> Duplicate
      </PromptButton>
    </div>
  );
}
