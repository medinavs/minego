import { NavLink } from "react-router-dom";
import { motion } from "framer-motion";
import { LayoutGrid, Package, Settings } from "lucide-react";
import { useSystemInfo } from "@/entities/system";
import { cn, gb } from "@/shared/lib/utils";

const nav = [
  { to: "/", label: "Dashboard", icon: LayoutGrid, end: true },
  { to: "/browse", label: "Browse Content", icon: Package, end: false },
  { to: "/settings", label: "Settings", icon: Settings, end: false },
];

function Logo() {
  return (
    <svg viewBox="0 0 32 32" className="size-8 drop-shadow-[0_3px_8px_rgba(91,140,255,0.4)]" aria-hidden>
      <path d="M16 4 L28 11 L16 18 L4 11 Z" fill="#8aa6ff" />
      <path d="M4 11 L16 18 L16 30 L4 23 Z" fill="#5b8cff" />
      <path d="M28 11 L16 18 L16 30 L28 23 Z" fill="#6d5cf0" />
      <path d="M16 4 L28 11 L16 18 L4 11 Z" fill="none" stroke="#c2d0ff" strokeWidth="0.7" strokeLinejoin="round" opacity="0.6" />
    </svg>
  );
}

export function Sidebar() {
  const { data: sys } = useSystemInfo();
  const java = sys?.java?.length ? sys.java.map((j) => "Java " + j.Major).join(", ") : "none (auto-installs)";

  return (
    <aside className="flex w-[236px] shrink-0 flex-col glass border-r border-border p-3.5">
      <div className="mb-7 flex items-center gap-2.5 px-2 pt-1">
        <Logo />
        <span className="bg-gradient-to-r from-white to-[#b9c6ff] bg-clip-text text-xl font-bold tracking-tight text-transparent">
          Minego
        </span>
      </div>

      <nav className="flex flex-col gap-0.5">
        {nav.map(({ to, label, icon: Icon, end }) => (
          <NavLink key={to} to={to} end={end}>
            {({ isActive }) => (
              <div
                className={cn(
                  "relative flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors",
                  isActive ? "text-foreground" : "text-muted-foreground hover:bg-white/[0.05] hover:text-foreground"
                )}
              >
                {isActive && (
                  <motion.span
                    layoutId="nav-active"
                    className="absolute inset-0 rounded-lg bg-primary/15 ring-1 ring-inset ring-primary/25"
                    transition={{ type: "spring", stiffness: 400, damping: 32 }}
                  />
                )}
                <Icon className={cn("relative z-10 size-[18px]", isActive && "text-primary")} />
                <span className="relative z-10">{label}</span>
              </div>
            )}
          </NavLink>
        ))}
      </nav>

      <div className="mt-auto space-y-1 border-t border-border px-3 pt-3.5 text-xs text-muted-foreground">
        {sys && (
          <>
            <div>
              <b className="font-semibold text-foreground">CPU</b> {sys.cpuCores} cores
            </div>
            <div>
              <b className="font-semibold text-foreground">RAM</b> {gb(sys.ramTotalMB)}
            </div>
            <div>
              <b className="font-semibold text-foreground">Disk free</b> {gb(sys.diskFreeMB)}
            </div>
            <div>
              <b className="font-semibold text-foreground">Java</b> {java}
            </div>
          </>
        )}
      </div>
    </aside>
  );
}
