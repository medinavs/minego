import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Share2, Copy } from "lucide-react";
import { usePlayitStatus, usePlayitAddress, usePlayitActions } from "@/entities/playit";
import type { ServerView } from "@/entities/server";
import { Button } from "@/shared/ui/button";
import { onEvent, openURL } from "@/shared/lib/wails";

export function PlayitShare({ v }: { v: ServerView }) {
  const { data: status } = usePlayitStatus(true);
  const { data: addr } = usePlayitAddress(v.ID, true);
  const { connect, enable } = usePlayitActions();
  const qc = useQueryClient();

  useEffect(() => {
    const off1 = onEvent("playit:authed", () => {
      toast.success("playit.gg connected");
      qc.invalidateQueries({ queryKey: ["playit"] });
    });
    const off2 = onEvent("playit:error", (m) => toast.error("playit.gg: " + String(m)));
    return () => {
      off1();
      off2();
    };
  }, [qc]);

  const connected = status?.installed && status?.authed;

  return (
    <div className="glass mb-4 flex flex-wrap items-center gap-3.5 rounded-lg p-4">
      <span className="flex items-center gap-2 font-semibold">
        <Share2 className="size-4 text-primary" /> Share online
      </span>

      {!connected ? (
        <>
          <span className="text-sm text-muted-foreground">
            Connect a free playit.gg account to share over the internet — no port forwarding.
          </span>
          <Button
            className="ml-auto"
            variant="default"
            disabled={connect.isPending}
            onClick={() =>
              connect.mutate(undefined, {
                onSuccess: (url) => {
                  openURL(url);
                  toast.info("Approve the tunnel in your browser…");
                },
                onError: (e) => toast.error(String(e)),
              })
            }
          >
            Connect playit.gg
          </Button>
        </>
      ) : addr ? (
        <>
          <button
            onClick={() => {
              navigator.clipboard.writeText(addr);
              toast.success("Address copied");
            }}
            className="flex items-center gap-2 rounded-md border border-[rgba(62,207,142,0.25)] bg-[rgba(62,207,142,0.1)] px-3 py-1.5 font-mono text-sm text-brand-green"
            title="Click to copy"
          >
            {addr} <Copy className="size-3.5 opacity-70" />
          </button>
          <span className="text-sm text-muted-foreground">{status?.running ? "● tunnel online" : "○ agent stopped"}</span>
        </>
      ) : (
        <>
          <span className="text-sm text-muted-foreground">Account connected. Create a public address for this server.</span>
          <Button
            className="ml-auto"
            variant="default"
            disabled={enable.isPending}
            onClick={() =>
              enable.mutate(v.ID, {
                onSuccess: (a) => toast.success("Public address: " + a),
                onError: (e) => toast.error(String(e)),
              })
            }
          >
            Enable Sharing
          </Button>
        </>
      )}
    </div>
  );
}
