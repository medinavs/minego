import { useEffect, useMemo, useState } from "react";
import { Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/shared/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter, DialogTrigger } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { Label } from "@/shared/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/ui/select";
import { Spinner } from "@/shared/ui/misc";
import { useVersions } from "@/entities/system";
import { useServerActions } from "@/entities/server";

const SOFTWARE = ["vanilla", "paper", "purpur", "fabric", "quilt", "forge", "neoforge", "spigot"];

export function CreateServerDialog() {
  const [open, setOpen] = useState(false);
  const { data: versions } = useVersions();
  const { create } = useServerActions();

  const [name, setName] = useState("My Server");
  const [type, setType] = useState("paper");
  const [mc, setMc] = useState("");
  const [ram, setRam] = useState(2048);

  const releases = useMemo(() => (versions ?? []).filter((v) => v.Type === "release"), [versions]);
  useEffect(() => {
    if (!mc && releases.length) setMc(releases[0].ID);
  }, [releases, mc]);

  function submit() {
    create.mutate(
      { name, type, mcVersion: mc, memoryMB: ram },
      {
        onSuccess: () => {
          toast.success(`Server “${name}” created`);
          setOpen(false);
        },
        onError: (e) => toast.error(String(e)),
      }
    );
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="default">
          <Plus /> Create Server
        </Button>
      </DialogTrigger>
      <DialogContent className="w-[480px]">
        <DialogHeader>
          <DialogTitle>Create a server</DialogTitle>
        </DialogHeader>

        <div className="space-y-4">
          <div className="space-y-1.5">
            <Label>Server name</Label>
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="My Server" />
          </div>

          <div className="grid grid-cols-2 gap-3.5">
            <div className="space-y-1.5">
              <Label>Minecraft version</Label>
              <Select value={mc} onValueChange={setMc}>
                <SelectTrigger>
                  <SelectValue placeholder="Version" />
                </SelectTrigger>
                <SelectContent>
                  {releases.slice(0, 60).map((v) => (
                    <SelectItem key={v.ID} value={v.ID}>
                      {v.ID}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label>Software</Label>
              <Select value={type} onValueChange={setType}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {SOFTWARE.map((s) => (
                    <SelectItem key={s} value={s} className="capitalize">
                      {s}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="space-y-1.5">
            <Label>RAM (MB)</Label>
            <Input type="number" min={512} step={512} value={ram} onChange={(e) => setRam(Number(e.target.value))} />
          </div>
        </div>

        <DialogFooter>
          <Button variant="ghost" onClick={() => setOpen(false)}>
            Cancel
          </Button>
          <Button variant="default" onClick={submit} disabled={create.isPending || !mc}>
            {create.isPending && <Spinner className="text-white" />}
            Create
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
