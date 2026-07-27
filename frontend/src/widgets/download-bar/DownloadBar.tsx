import { useEffect, useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { toast } from "sonner";
import { ChevronDown, ChevronUp, Loader2 } from "lucide-react";
import { onEvent } from "@/shared/lib/wails";
import { fmtBytes, cn } from "@/shared/lib/utils";

interface Snapshot {
  id: string;
  label: string;
  state: "active" | "done" | "error";
  err: string;
  total: number;
  done: number;
}

export function DownloadBar() {
  const [jobs, setJobs] = useState<Snapshot[]>([]);
  const [collapsed, setCollapsed] = useState(false);

  useEffect(() => {
    const off1 = onEvent("downloads", (snap) => setJobs((snap as Snapshot[]) ?? []));
    const off2 = onEvent("provider:error", (m) => toast.error(String(m)));
    return () => {
      off1();
      off2();
    };
  }, []);

  const active = jobs.filter((j) => j.state === "active").length;

  return (
    <AnimatePresence>
      {jobs.length > 0 && (
        <motion.div
          initial={{ y: "100%" }}
          animate={{ y: 0 }}
          exit={{ y: "100%" }}
          transition={{ type: "spring", stiffness: 300, damping: 30 }}
          className="glass fixed bottom-0 left-[236px] right-0 z-40 border-t border-border shadow-[0_-14px_40px_-18px_rgba(0,0,0,0.7)]"
        >
          <div className="flex items-center gap-2.5 border-b border-border px-4 py-2 text-[13px] font-semibold">
            {active > 0 && <Loader2 className="size-3.5 animate-spin text-primary" />}
            <span>{active > 0 ? `Downloading ${active} item${active > 1 ? "s" : ""}…` : "Downloads"}</span>
            <button
              onClick={() => setCollapsed((c) => !c)}
              className="ml-auto rounded-md p-1 text-muted-foreground hover:bg-white/[0.06] hover:text-foreground"
            >
              {collapsed ? <ChevronUp className="size-4" /> : <ChevronDown className="size-4" />}
            </button>
          </div>
          {!collapsed && (
            <div className="max-h-[34vh] space-y-2 overflow-y-auto px-4 py-3">
              {jobs.map((j) => (
                <DownloadRow key={j.id} job={j} />
              ))}
            </div>
          )}
        </motion.div>
      )}
    </AnimatePresence>
  );
}

function DownloadRow({ job }: { job: Snapshot }) {
  const pct = job.total > 0 ? Math.min(100, Math.round((job.done / job.total) * 100)) : 0;
  const label =
    job.state === "error" ? "Failed" : job.state === "done" ? "Done" : job.total > 0 ? `${fmtBytes(job.done)} / ${fmtBytes(job.total)}` : fmtBytes(job.done);
  const dot =
    job.state === "error" ? "bg-brand-red shadow-brand-red" : job.state === "done" ? "bg-brand-green shadow-brand-green" : "bg-primary shadow-primary";
  const fill =
    job.state === "error" ? "bg-brand-red" : job.state === "done" ? "bg-brand-green" : "bg-gradient-to-r from-brand-blue to-brand-violet";

  return (
    <div className="flex items-center gap-3.5">
      <div className="flex w-[260px] shrink-0 items-center gap-2 truncate text-[13px]">
        <span className={cn("size-2 shrink-0 rounded-full shadow-[0_0_8px]", dot)} />
        <span className="truncate">{job.label}</span>
      </div>
      <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-white/[0.08]">
        {job.total > 0 || job.state !== "active" ? (
          <div className={cn("h-full rounded-full transition-[width] duration-200", fill)} style={{ width: `${job.state === "done" ? 100 : pct}%` }} />
        ) : (
          <div className={cn("h-full w-1/3 rounded-full animate-shimmer", fill)} />
        )}
      </div>
      <div className="w-[110px] shrink-0 text-right text-xs tabular-nums text-muted-foreground">{label}</div>
    </div>
  );
}
