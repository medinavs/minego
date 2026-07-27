import { useNavigate } from "react-router-dom";
import { motion } from "framer-motion";
import { StatusDot } from "@/shared/ui/misc";
import { Badge } from "@/shared/ui/badge";
import type { ServerView } from "@/entities/server";

export function ServerCard({ v }: { v: ServerView }) {
  const navigate = useNavigate();
  return (
    <motion.button
      layout
      whileHover={{ y: -3 }}
      whileTap={{ scale: 0.99 }}
      transition={{ type: "spring", stiffness: 400, damping: 30 }}
      onClick={() => navigate(`/server/${v.ID}`)}
      className="glass rounded-lg p-5 text-left transition-shadow hover:shadow-[0_24px_60px_-20px_rgba(0,0,0,0.75)]"
    >
      <h3 className="flex items-center gap-2.5 text-[17px] font-semibold">
        <StatusDot state={v.Status.State} />
        {v.Name}
      </h3>
      <div className="my-3.5 flex flex-wrap gap-2">
        <Badge>{v.Type}</Badge>
        <Badge>MC {v.MCVersion}</Badge>
        <Badge>{v.MemoryMB} MB</Badge>
      </div>
      <div className="text-xs capitalize text-muted-foreground">
        {v.Status.State}
        {v.Status.PID ? ` · PID ${v.Status.PID}` : ""}
      </div>
    </motion.button>
  );
}
