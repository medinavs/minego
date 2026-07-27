import * as React from "react";
import { Loader2 } from "lucide-react";
import { cn } from "@/shared/lib/utils";

export function Spinner({ className }: { className?: string }) {
  return <Loader2 className={cn("size-4 animate-spin text-primary", className)} />;
}

export function Skeleton({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("animate-pulse rounded-md bg-white/[0.06]", className)} {...props} />;
}

export function Empty({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <div
      className={cn(
        "rounded-lg border border-dashed border-border bg-white/[0.02] p-12 text-center text-muted-foreground",
        className
      )}
    >
      {children}
    </div>
  );
}

/** A status dot matching a server run state. */
export function StatusDot({ state, className }: { state?: string; className?: string }) {
  const color =
    state === "running"
      ? "bg-brand-green shadow-[0_0_10px] shadow-brand-green"
      : state === "crashed"
      ? "bg-brand-red shadow-[0_0_10px] shadow-brand-red"
      : state === "starting" || state === "stopping"
      ? "bg-brand-amber shadow-[0_0_10px] shadow-brand-amber"
      : "bg-muted-foreground";
  return <span className={cn("inline-block size-2.5 shrink-0 rounded-full", color, className)} />;
}
