import { motion } from "framer-motion";
import { Download } from "lucide-react";
import type { Item } from "@/entities/content";
import { Button } from "@/shared/ui/button";
import { Spinner } from "@/shared/ui/misc";
import { fmtDownloads } from "@/shared/lib/utils";

export function ContentCard({
  item,
  onInstall,
  installing,
}: {
  item: Item;
  onInstall: (item: Item) => void;
  installing?: boolean;
}) {
  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      whileHover={{ y: -2 }}
      transition={{ type: "spring", stiffness: 400, damping: 32 }}
      className="glass flex gap-3.5 rounded-lg p-4"
    >
      <img
        src={item.iconURL || undefined}
        onError={(e) => (e.currentTarget.style.visibility = "hidden")}
        className="size-[52px] shrink-0 rounded-lg bg-white/[0.05] object-cover"
        alt=""
      />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2 truncate font-semibold">
          {item.title}
          <span className="rounded-full bg-white/[0.08] px-2 py-0.5 text-[10.5px] capitalize text-muted-foreground">
            {item.provider}
          </span>
        </div>
        <div className="mt-1 line-clamp-2 text-[13px] text-muted-foreground">{item.description}</div>
        <div className="mt-1 text-xs text-muted-foreground">
          by {item.author || "?"} · {fmtDownloads(item.downloads)} downloads
        </div>
      </div>
      <Button variant="default" className="self-center" onClick={() => onInstall(item)} disabled={installing}>
        {installing ? <Spinner className="text-white" /> : <Download />}
        Install
      </Button>
    </motion.div>
  );
}
