import { useState } from "react";
import { toast } from "sonner";
import { Heart, Beef, Flame, Plane, Ban, Skull, Shield, UserPlus, X } from "lucide-react";
import { isRunning, type ServerView } from "@/entities/server";
import { usePlayers, usePlayerActions } from "@/entities/player";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Empty } from "@/shared/ui/misc";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "@/shared/ui/dialog";

const onError = (e: unknown) => toast.error(String(e));

export function PlayersTab({ v }: { v: ServerView }) {
  const running = isRunning(v);
  const { data } = usePlayers(v.ID, running);
  const a = usePlayerActions(v.ID);
  const [name, setName] = useState("");
  const [tp, setTp] = useState<string | null>(null);

  return (
    <div>
      <div className="mb-4 flex flex-wrap items-center gap-2">
        <b className="text-sm">Online</b>
        <div className="flex-1" />
        <Input className="w-48" placeholder="player name" value={name} onChange={(e) => setName(e.target.value)} />
        <Button variant="secondary" onClick={() => name && a.whitelistAdd.mutate(name, { onError })}>
          <UserPlus /> Whitelist
        </Button>
        <Button variant="secondary" onClick={() => name && a.op.mutate(name, { onError })}>
          <Shield /> Op
        </Button>
      </div>

      {!running ? (
        <Empty>Start the server to manage players.</Empty>
      ) : !data?.online.length ? (
        <Empty>No players online.</Empty>
      ) : (
        <div className="flex flex-col gap-2.5">
          {data.online.map((p) => (
            <div key={p} className="glass flex flex-wrap items-center gap-2 rounded-lg px-4 py-3">
              <span className="mr-2 font-medium">🧍 {p}</span>
              <div className="flex-1" />
              <Button size="sm" variant="secondary" onClick={() => a.heal.mutate(p, { onError })}>
                <Heart className="text-brand-green" /> Heal
              </Button>
              <Button size="sm" variant="secondary" onClick={() => a.feed.mutate(p, { onError })}>
                <Beef className="text-brand-amber" /> Feed
              </Button>
              <Button size="sm" variant="secondary" onClick={() => a.starve.mutate(p, { onError })}>
                <Flame className="text-brand-red" /> Starve
              </Button>
              <Button size="sm" variant="secondary" onClick={() => setTp(p)}>
                <Plane /> Teleport
              </Button>
              <Button size="sm" variant="secondary" onClick={() => a.op.mutate(p, { onError })}>
                Op
              </Button>
              <Button size="sm" variant="secondary" onClick={() => a.kick.mutate(p, { onError })}>
                Kick
              </Button>
              <Button size="sm" variant="destructive" onClick={() => a.kill.mutate(p, { onError })}>
                <Skull /> Kill
              </Button>
              <Button size="sm" variant="destructive" onClick={() => a.ban.mutate(p, { onError })}>
                <Ban /> Ban
              </Button>
            </div>
          ))}
        </div>
      )}

      <Chips title="Whitelist" names={data?.whitelist ?? []} onRemove={(n) => a.whitelistRemove.mutate(n, { onError })} />
      <Chips title="Operators" names={data?.ops ?? []} onRemove={(n) => a.deop.mutate(n, { onError })} />

      {tp && <TeleportDialog player={tp} onClose={() => setTp(null)} onTeleport={(x, y, z) => a.teleport.mutate({ name: tp, x, y, z }, { onError })} />}
    </div>
  );
}

function Chips({ title, names, onRemove }: { title: string; names: string[]; onRemove: (n: string) => void }) {
  return (
    <>
      <h3 className="mb-3 mt-6 text-xs font-semibold uppercase tracking-wider text-muted-foreground">{title}</h3>
      <div className="flex flex-wrap gap-2">
        {names.length === 0 ? (
          <span className="text-sm text-muted-foreground">none</span>
        ) : (
          names.map((n) => (
            <span key={n} className="flex items-center gap-2 rounded-full border border-border bg-white/[0.06] px-3 py-1 text-sm">
              {n}
              <button onClick={() => onRemove(n)} className="text-muted-foreground hover:text-brand-red">
                <X className="size-3.5" />
              </button>
            </span>
          ))
        )}
      </div>
    </>
  );
}

function TeleportDialog({ player, onClose, onTeleport }: { player: string; onClose: () => void; onTeleport: (x: string, y: string, z: string) => void }) {
  const [x, setX] = useState("~");
  const [y, setY] = useState("~");
  const [z, setZ] = useState("~");
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Teleport {player}</DialogTitle>
        </DialogHeader>
        <p className="mb-3 text-sm text-muted-foreground">Use a number, or ~ / ^ for relative.</p>
        <div className="grid grid-cols-3 gap-3">
          <Input value={x} onChange={(e) => setX(e.target.value)} placeholder="X" />
          <Input value={y} onChange={(e) => setY(e.target.value)} placeholder="Y" />
          <Input value={z} onChange={(e) => setZ(e.target.value)} placeholder="Z" />
        </div>
        <DialogFooter>
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="default"
            onClick={() => {
              onClose();
              onTeleport(x, y, z);
            }}
          >
            Teleport
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
