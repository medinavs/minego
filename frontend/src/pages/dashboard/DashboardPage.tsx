import { Download } from "lucide-react";
import { toast } from "sonner";
import { useServers, useServerActions } from "@/entities/server";
import { useSystemInfo } from "@/entities/system";
import { ServerCard } from "@/widgets/server-card/ServerCard";
import { CreateServerDialog } from "@/features/create-server/CreateServerDialog";
import { Button } from "@/shared/ui/button";
import { Empty } from "@/shared/ui/misc";
import { gb } from "@/shared/lib/utils";

function Stat({ label, value, sub, pct }: { label: string; value: string; sub?: string; pct?: number }) {
  return (
    <div className="glass rounded-lg p-5">
      <div className="text-[11.5px] font-semibold uppercase tracking-wide text-muted-foreground">{label}</div>
      <div className="mt-2 text-2xl font-bold tracking-tight">{value}</div>
      {pct !== undefined && (
        <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-white/[0.08]">
          <div className="h-full rounded-full bg-gradient-to-r from-brand-blue to-brand-violet transition-[width] duration-500" style={{ width: `${pct}%` }} />
        </div>
      )}
      {sub && <div className="mt-1.5 text-xs text-muted-foreground">{sub}</div>}
    </div>
  );
}

export function DashboardPage() {
  const { data: servers = [] } = useServers();
  const { data: sys } = useSystemInfo();
  const { importServer } = useServerActions();

  const running = servers.filter((s) => s.Status.State === "running").length;
  const ramPct = sys?.ramTotalMB ? Math.round((sys.ramUsedMB / sys.ramTotalMB) * 100) : 0;
  const diskPct = sys?.diskTotalMB ? Math.round(((sys.diskTotalMB - sys.diskFreeMB) / sys.diskTotalMB) * 100) : 0;

  return (
    <div className="animate-fade-up">
      <header className="mb-6 flex items-center gap-3.5">
        <h1 className="text-[27px] font-bold tracking-tight">Dashboard</h1>
        <div className="flex-1" />
        <Button
          variant="secondary"
          disabled={importServer.isPending}
          onClick={() =>
            importServer.mutate(undefined, {
              onSuccess: (s) => s?.ID && toast.success("Imported " + s.Name),
              onError: (e) => toast.error(String(e)),
            })
          }
        >
          <Download /> Import Server
        </Button>
        <CreateServerDialog />
      </header>

      {sys && (
        <div className="grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-4">
          <Stat label="Servers" value={String(servers.length)} sub={`${running} running`} />
          <Stat label="System RAM" value={`${ramPct}%`} pct={ramPct} sub={`${gb(sys.ramUsedMB)} / ${gb(sys.ramTotalMB)}`} />
          <Stat label="Disk" value={`${diskPct}%`} pct={diskPct} sub={`${gb(sys.diskFreeMB)} free`} />
          <Stat label="CPU" value={String(sys.cpuCores)} sub="cores" />
        </div>
      )}

      <h2 className="mb-4 mt-7 text-xs font-semibold uppercase tracking-wider text-muted-foreground">Servers</h2>
      {servers.length ? (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(300px,1fr))] gap-4">
          {servers.map((v) => (
            <ServerCard key={v.ID} v={v} />
          ))}
        </div>
      ) : (
        <Empty>No servers yet — click “Create Server” to make your first one.</Empty>
      )}
    </div>
  );
}
