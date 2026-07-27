import { toast } from "sonner";
import { Plus, Archive } from "lucide-react";
import type { ServerView } from "@/entities/server";
import { useBackups, useBackupActions } from "@/entities/ops";
import { Button } from "@/shared/ui/button";
import { ConfirmButton } from "@/shared/ui/confirm";
import { Empty, Spinner } from "@/shared/ui/misc";
import { fmtBytes } from "@/shared/lib/utils";

const onError = (e: unknown) => toast.error(String(e));

export function BackupsTab({ v }: { v: ServerView }) {
  const { data = [] } = useBackups(v.ID, true);
  const a = useBackupActions(v.ID);
  return (
    <div>
      <div className="mb-4 flex items-center gap-2">
        <b className="text-sm">Backups</b>
        <span className="text-xs text-muted-foreground">keeps the last 10</span>
        <div className="flex-1" />
        <Button
          variant="default"
          disabled={a.create.isPending}
          onClick={() => a.create.mutate(undefined, { onSuccess: () => toast.success("Backup created"), onError })}
        >
          {a.create.isPending ? <Spinner className="text-white" /> : <Plus />} Create Backup
        </Button>
      </div>
      {data.length === 0 ? (
        <Empty>No backups yet.</Empty>
      ) : (
        <div className="flex flex-col gap-2.5">
          {data.map((b) => (
            <div key={b.name} className="glass flex items-center gap-3 rounded-lg px-4 py-3">
              <Archive className="size-4 text-muted-foreground" />
              <span className="font-mono text-sm">{b.name}</span>
              <span className="text-xs text-muted-foreground">{fmtBytes(b.size)}</span>
              <div className="flex-1" />
              <ConfirmButton
                size="sm"
                variant="secondary"
                title="Restore backup"
                description={`Restore “${b.name}”? This overwrites current files and stops the server.`}
                danger
                confirmText="Restore"
                onConfirm={() => a.restore.mutate(b.name, { onSuccess: () => toast.success("Restored"), onError })}
              >
                Restore
              </ConfirmButton>
              <ConfirmButton
                size="sm"
                variant="destructive"
                title="Delete backup"
                description="Delete this backup?"
                danger
                confirmText="Delete"
                onConfirm={() => a.remove.mutate(b.name, { onError })}
              >
                Delete
              </ConfirmButton>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
