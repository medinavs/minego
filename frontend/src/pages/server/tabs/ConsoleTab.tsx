import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { Copy, Download, Trash2 } from "lucide-react";
import { isRunning, useServerActions, type ServerView } from "@/entities/server";
import { call, onEvent } from "@/shared/lib/wails";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { cn } from "@/shared/lib/utils";

interface LogLine {
  Time: string;
  Stream: string;
  Text: string;
}

export function ConsoleTab({ v }: { v: ServerView }) {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [filter, setFilter] = useState("");
  const [cmd, setCmd] = useState("");
  const boxRef = useRef<HTMLDivElement>(null);
  const { send } = useServerActions();
  const running = isRunning(v);

  useEffect(() => {
    let mounted = true;
    call<LogLine[]>("ConsoleHistory", v.ID).then((h) => mounted && setLines(h ?? []));
    const off = onEvent("console:" + v.ID, (line) => setLines((prev) => [...prev, line as LogLine]));
    return () => {
      mounted = false;
      off();
    };
  }, [v.ID]);

  useEffect(() => {
    const el = boxRef.current;
    if (el && el.scrollHeight - el.scrollTop - el.clientHeight < 60) el.scrollTop = el.scrollHeight;
  }, [lines]);

  const shown = filter ? lines.filter((l) => l.Text.toLowerCase().includes(filter.toLowerCase())) : lines;

  return (
    <div>
      <div className="mb-3 flex items-center gap-2">
        <Input className="w-56" placeholder="Filter lines…" value={filter} onChange={(e) => setFilter(e.target.value)} />
        <div className="flex-1" />
        <Button variant="secondary" size="sm" onClick={() => { navigator.clipboard.writeText(shown.map((l) => l.Text).join("\n")); toast.success("Console copied"); }}>
          <Copy /> Copy
        </Button>
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            const blob = new Blob([shown.map((l) => l.Text).join("\n")], { type: "text/plain" });
            const a = document.createElement("a");
            a.href = URL.createObjectURL(blob);
            a.download = `console-${v.ID}.txt`;
            a.click();
            URL.revokeObjectURL(a.href);
          }}
        >
          <Download /> Logs
        </Button>
        <Button variant="secondary" size="sm" onClick={() => setLines([])}>
          <Trash2 /> Clear
        </Button>
      </div>

      <div
        ref={boxRef}
        className="h-[calc(100vh-360px)] min-h-60 select-text overflow-y-auto rounded-lg border border-border bg-black/55 p-4 font-mono text-[13px] leading-relaxed backdrop-blur-sm"
      >
        {shown.map((l, i) => (
          <div
            key={i}
            className={cn(
              "whitespace-pre-wrap break-words",
              l.Stream === "err" ? "text-brand-red" : l.Stream === "sys" ? "italic text-brand-amber" : "text-[#cfd3dc]"
            )}
          >
            {l.Text}
          </div>
        ))}
      </div>

      <form
        className="mt-3 flex gap-2.5"
        onSubmit={(e) => {
          e.preventDefault();
          const c = cmd.trim();
          if (!c) return;
          send.mutate({ id: v.ID, cmd: c }, { onError: (err) => toast.error(String(err)) });
          setCmd("");
        }}
      >
        <Input
          disabled={!running}
          placeholder={running ? "Type a command (e.g. say hello) and press Enter" : "Server is not running"}
          value={cmd}
          onChange={(e) => setCmd(e.target.value)}
        />
        <Button type="submit" variant="secondary" disabled={!running}>
          Send
        </Button>
      </form>
    </div>
  );
}
