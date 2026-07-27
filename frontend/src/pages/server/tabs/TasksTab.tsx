import { useState } from "react";
import { toast } from "sonner";
import { Plus, Clock } from "lucide-react";
import type { ServerView } from "@/entities/server";
import { useSchedules, useScheduleActions } from "@/entities/ops";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/ui/select";
import { Empty } from "@/shared/ui/misc";

const ACTIONS = ["restart", "backup", "stop", "start", "command"];
const onError = (e: unknown) => toast.error(String(e));

export function TasksTab({ v }: { v: ServerView }) {
  const { data = [] } = useSchedules(v.ID, true);
  const a = useScheduleActions(v.ID);
  const [action, setAction] = useState("restart");
  const [cron, setCron] = useState("0 4 * * *");
  const [command, setCommand] = useState("");

  return (
    <div>
      <form
        className="mb-3 flex flex-wrap gap-2.5"
        onSubmit={(e) => {
          e.preventDefault();
          a.add.mutate({ serverID: v.ID, cron, action, command, enabled: true }, { onSuccess: () => toast.success("Task added"), onError });
        }}
      >
        <Select value={action} onValueChange={setAction}>
          <SelectTrigger className="w-40 capitalize">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {ACTIONS.map((x) => (
              <SelectItem key={x} value={x} className="capitalize">
                {x === "command" ? "Run command" : x}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Input className="min-w-[200px] flex-1" placeholder="Cron, e.g. 0 4 * * *  or  @every 6h" value={cron} onChange={(e) => setCron(e.target.value)} />
        {action === "command" && <Input className="min-w-[160px] flex-1" placeholder="command" value={command} onChange={(e) => setCommand(e.target.value)} />}
        <Button type="submit" variant="default">
          <Plus /> Add task
        </Button>
      </form>
      <p className="mb-4 text-xs text-muted-foreground">
        Cron: <code className="rounded bg-white/[0.08] px-1.5 py-0.5 font-mono">min hour day month weekday</code>. Examples:{" "}
        <code className="rounded bg-white/[0.08] px-1.5 py-0.5 font-mono">0 4 * * *</code> = 4 AM daily ·{" "}
        <code className="rounded bg-white/[0.08] px-1.5 py-0.5 font-mono">@every 6h</code>
      </p>

      {data.length === 0 ? (
        <Empty>No scheduled tasks.</Empty>
      ) : (
        <div className="flex flex-col gap-2.5">
          {data.map((s) => (
            <div key={s.id} className="glass flex items-center gap-3 rounded-lg px-4 py-3">
              <Clock className="size-4 text-muted-foreground" />
              <span className="font-medium capitalize">{s.action}</span>
              {s.command && <span className="font-mono text-sm text-muted-foreground">{s.command}</span>}
              <span className="font-mono text-sm text-muted-foreground">{s.cron}</span>
              <div className="flex-1" />
              <Button size="sm" variant="destructive" onClick={() => a.remove.mutate(s.id, { onError })}>
                Delete
              </Button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
