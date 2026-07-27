import { useEffect, useState } from "react";
import { toast } from "sonner";
import type { ServerView } from "@/entities/server";
import { useProperties, useSaveProperties, type Prop } from "@/entities/files";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Empty, Spinner } from "@/shared/ui/misc";

export function PropertiesTab({ v }: { v: ServerView }) {
  const { data, isLoading } = useProperties(v.ID, true);
  const save = useSaveProperties(v.ID);
  const [props, setProps] = useState<Prop[]>([]);

  useEffect(() => {
    if (data) setProps(data);
  }, [data]);

  if (isLoading) return <Empty><Spinner className="mr-2 inline" /> Loading…</Empty>;
  if (!props.length) return <Empty>No server.properties yet — start the server once to generate it.</Empty>;

  return (
    <div>
      <div className="grid grid-cols-2 gap-x-5 gap-y-3">
        {props.map((p, i) => (
          <div key={p.key} className="flex flex-col gap-1">
            <label className="font-mono text-xs text-muted-foreground">{p.key}</label>
            <Input
              value={p.value}
              onChange={(e) => setProps((prev) => prev.map((x, j) => (j === i ? { ...x, value: e.target.value } : x)))}
            />
          </div>
        ))}
      </div>
      <div className="mt-5 flex justify-end">
        <Button
          variant="default"
          disabled={save.isPending}
          onClick={() => save.mutate(props, { onSuccess: () => toast.success("Properties saved"), onError: (e) => toast.error(String(e)) })}
        >
          {save.isPending && <Spinner className="text-white" />} Save properties
        </Button>
      </div>
    </div>
  );
}
