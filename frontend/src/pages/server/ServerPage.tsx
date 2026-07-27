import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { toast } from "sonner";
import { ArrowLeft, AlertTriangle } from "lucide-react";
import { isRunning, useServers } from "@/entities/server";
import { useMetrics } from "@/entities/ops";
import { ServerActions } from "@/features/server-actions/ServerActions";
import { PlayitShare } from "@/widgets/playit-share/PlayitShare";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/shared/ui/tabs";
import { Button } from "@/shared/ui/button";
import { StatusDot, Empty } from "@/shared/ui/misc";
import { onEvent } from "@/shared/lib/wails";
import { ConsoleTab } from "./tabs/ConsoleTab";
import { FilesTab } from "./tabs/FilesTab";
import { ContentTab } from "./tabs/ContentTab";
import { PropertiesTab } from "./tabs/PropertiesTab";
import { WorldsTab } from "./tabs/WorldsTab";
import { PlayersTab } from "./tabs/PlayersTab";
import { BackupsTab } from "./tabs/BackupsTab";
import { TasksTab } from "./tabs/TasksTab";

function uptime(s: number) {
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  return h > 0 ? `${h}h ${m}m` : `${m}m`;
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-col">
      <span className="text-xl font-bold">{value}</span>
      <span className="text-[11px] uppercase tracking-wide text-muted-foreground">{label}</span>
    </div>
  );
}

const TABS = [
  { value: "console", label: "Console", Comp: ConsoleTab },
  { value: "files", label: "Files", Comp: FilesTab },
  { value: "content", label: "Add Content", Comp: ContentTab },
  { value: "props", label: "Properties", Comp: PropertiesTab },
  { value: "worlds", label: "Worlds", Comp: WorldsTab },
  { value: "players", label: "Players", Comp: PlayersTab },
  { value: "backups", label: "Backups", Comp: BackupsTab },
  { value: "tasks", label: "Tasks", Comp: TasksTab },
];

export function ServerPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const { data: servers } = useServers();
  const v = servers?.find((s) => s.ID === id);
  const running = isRunning(v);
  const { data: metrics } = useMetrics(id, !!v && running);
  const [crash, setCrash] = useState<string | null>(null);

  useEffect(() => {
    const off1 = onEvent("server:crashed", (d) => {
      const data = d as { id: string; diagnosis?: { cause: string; suggestion: string }[] };
      if (data?.id === id) {
        const diag = data.diagnosis?.[0];
        setCrash(diag ? `${diag.cause} — ${diag.suggestion}` : "Server crashed");
      }
    });
    const off2 = onEvent("server:autoheal", (d) => {
      const data = d as { id: string; disabled?: string[] };
      if (data?.id === id) toast.info(`Auto-disabled client-only mods: ${(data.disabled ?? []).join(", ")}`);
    });
    return () => {
      off1();
      off2();
    };
  }, [id]);

  useEffect(() => {
    if (running) setCrash(null);
  }, [running]);

  if (!v) return <Empty>Server not found.</Empty>;

  return (
    <div className="animate-fade-up pb-4">
      <header className="mb-4 flex items-center gap-3">
        <Button variant="ghost" size="icon" onClick={() => navigate("/")}>
          <ArrowLeft />
        </Button>
        <h1 className="flex items-center gap-2.5 text-[27px] font-bold tracking-tight">
          <StatusDot state={v.Status.State} /> {v.Name}
        </h1>
        <div className="flex-1" />
        <ServerActions v={v} />
      </header>

      <div className="mb-4 flex flex-wrap gap-5 text-[13px] text-muted-foreground">
        <span>
          <b className="capitalize text-foreground">{v.Type}</b> · MC {v.MCVersion}
        </span>
        <span>
          <b className="text-foreground">{v.MemoryMB}</b> MB
        </span>
        <span>
          State: <b className="capitalize text-foreground">{v.Status.State}</b>
        </span>
        {v.Status.PID ? (
          <span>
            PID <b className="text-foreground">{v.Status.PID}</b>
          </span>
        ) : null}
      </div>

      {running && metrics && metrics.state === "running" && (
        <div className="mb-4 flex flex-wrap gap-6">
          <Metric label="CPU" value={`${metrics.cpuPercent.toFixed(0)}%`} />
          <Metric label="RAM" value={`${metrics.ramMB} MB`} />
          <Metric label="Threads" value={String(metrics.threads)} />
          <Metric label="Uptime" value={uptime(metrics.uptimeSec)} />
        </div>
      )}

      {crash && (
        <div className="mb-4 rounded-lg border border-brand-red/50 bg-[rgba(255,92,108,0.1)] p-4">
          <h4 className="mb-1 flex items-center gap-2 font-semibold text-brand-red">
            <AlertTriangle className="size-4" /> Server crashed
          </h4>
          <p className="text-sm text-muted-foreground">{crash}</p>
        </div>
      )}

      <PlayitShare v={v} />

      <Tabs defaultValue="console">
        <TabsList>
          {TABS.map((t) => (
            <TabsTrigger key={t.value} value={t.value}>
              {t.label}
            </TabsTrigger>
          ))}
        </TabsList>
        {TABS.map(({ value, Comp }) => (
          <TabsContent key={value} value={value}>
            <Comp v={v} />
          </TabsContent>
        ))}
      </Tabs>
    </div>
  );
}
