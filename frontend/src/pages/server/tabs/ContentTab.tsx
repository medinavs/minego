import { useState } from "react";
import { Search } from "lucide-react";
import { toast } from "sonner";
import type { ServerView } from "@/entities/server";
import { useSearchContent, useInstallContent, type Item } from "@/entities/content";
import { ContentCard } from "@/widgets/content-card/ContentCard";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/ui/select";
import { Empty, Spinner } from "@/shared/ui/misc";

const TYPES = ["mod", "plugin", "resourcepack", "shader", "modpack"];

export function ContentTab({ v }: { v: ServerView }) {
  const [text, setText] = useState("");
  const [type, setType] = useState("mod");
  const [results, setResults] = useState<Item[] | null>(null);
  const search = useSearchContent();
  const install = useInstallContent();

  return (
    <div>
      <form
        className="mb-4 flex gap-2.5"
        onSubmit={(e) => {
          e.preventDefault();
          search.mutate({ serverID: v.ID, text, type }, { onSuccess: (r) => setResults(r ?? []), onError: (err) => toast.error(String(err)) });
        }}
      >
        <Input className="flex-1" placeholder="Search mods, plugins, resource packs…" value={text} onChange={(e) => setText(e.target.value)} />
        <Select value={type} onValueChange={setType}>
          <SelectTrigger className="w-44 capitalize">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {TYPES.map((t) => (
              <SelectItem key={t} value={t} className="capitalize">
                {t}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button type="submit" variant="default">
          <Search /> Search
        </Button>
      </form>

      {search.isPending ? (
        <Empty><Spinner className="mr-2 inline" /> Searching…</Empty>
      ) : results && results.length ? (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(340px,1fr))] gap-3">
          {results.map((item) => (
            <ContentCard
              key={item.provider + item.id}
              item={item}
              installing={install.isPending}
              onInstall={(it) =>
                install.mutate(
                  { serverID: v.ID, provider: it.provider, id: it.id, type },
                  { onSuccess: (files) => toast.success(`Installed: ${(files ?? []).join(", ")}`), onError: (err) => toast.error(String(err)) }
                )
              }
            />
          ))}
        </div>
      ) : results ? (
        <Empty>No results.</Empty>
      ) : (
        <Empty>Search Modrinth &amp; CurseForge to add content to this server.</Empty>
      )}
    </div>
  );
}
