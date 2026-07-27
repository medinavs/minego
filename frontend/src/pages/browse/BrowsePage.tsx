import { useEffect, useState } from "react";
import { Search } from "lucide-react";
import { toast } from "sonner";
import {
  useBrowse,
  useInstallContent,
  useInstallModpack,
  useLookupCurseForge,
  type Item,
} from "@/entities/content";
import { useServers } from "@/entities/server";
import { ContentCard } from "@/widgets/content-card/ContentCard";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Label } from "@/shared/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/ui/select";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "@/shared/ui/dialog";
import { Empty, Spinner } from "@/shared/ui/misc";

const TYPES = ["mod", "modpack", "plugin", "resourcepack", "shader"];
const LOADERS = ["", "fabric", "forge", "neoforge", "quilt", "paper"];
const SORTS = ["relevance", "downloads", "updated", "newest"];

export function BrowsePage() {
  const [text, setText] = useState("");
  const [type, setType] = useState("mod");
  const [loader, setLoader] = useState("");
  const [mc, setMc] = useState("");
  const [sort, setSort] = useState("relevance");
  const [cfId, setCfId] = useState("");
  const [results, setResults] = useState<Item[] | null>(null);

  const browse = useBrowse();
  const lookup = useLookupCurseForge();
  const [pending, setPending] = useState<{ item: Item } | null>(null);

  function runSearch() {
    const effectiveSort = text ? sort : "downloads";
    browse.mutate(
      { text, type, loader, mc, sort: effectiveSort },
      { onSuccess: (items) => setResults(items ?? []), onError: (e) => toast.error(String(e)) }
    );
  }

  // Populate on first open.
  useEffect(() => {
    if (results === null) runSearch();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function cfLookup() {
    if (!cfId.trim()) return;
    lookup.mutate(cfId.trim(), {
      onSuccess: (item) => setResults([item]),
      onError: (e) => toast.error(String(e)),
    });
  }

  return (
    <div className="animate-fade-up">
      <h1 className="mb-6 text-[27px] font-bold tracking-tight">Browse Content</h1>

      <form
        className="mb-3 flex flex-wrap gap-2.5"
        onSubmit={(e) => {
          e.preventDefault();
          runSearch();
        }}
      >
        <Input
          className="min-w-[240px] flex-1"
          placeholder="Search mods, modpacks, resource packs, shaders…"
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
        <FilterSelect value={type} onChange={setType} options={TYPES} className="w-40 capitalize" />
        <FilterSelect value={loader} onChange={setLoader} options={LOADERS} className="w-36" labelFor={(o) => o || "Any loader"} />
        <Input className="w-[150px]" placeholder="MC version" value={mc} onChange={(e) => setMc(e.target.value)} />
        <FilterSelect value={sort} onChange={setSort} options={SORTS} className="w-40 capitalize" />
        <Button type="submit" variant="default">
          <Search /> Search
        </Button>
      </form>

      <div className="glass mb-5 flex flex-wrap items-center gap-2.5 rounded-lg p-3.5">
        <span className="text-[12.5px] font-medium text-muted-foreground">
          CurseForge search blocked for your key? Install by Project ID:
        </span>
        <Input className="min-w-[220px] flex-1" placeholder="e.g. 238222" value={cfId} onChange={(e) => setCfId(e.target.value)} />
        <Button variant="secondary" onClick={cfLookup} disabled={lookup.isPending}>
          {lookup.isPending && <Spinner />} Fetch from CurseForge
        </Button>
      </div>

      {browse.isPending ? (
        <Empty>
          <Spinner className="mr-2 inline" /> Searching…
        </Empty>
      ) : results && results.length ? (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(340px,1fr))] gap-3">
          {results.map((item) => (
            <ContentCard key={item.provider + item.id} item={item} onInstall={(it) => setPending({ item: it })} />
          ))}
        </div>
      ) : (
        <Empty>No results. Adjust the filters and try again.</Empty>
      )}

      {pending &&
        (pending.item.type === "modpack" ? (
          <ModpackDialog item={pending.item} mc={mc} onClose={() => setPending(null)} />
        ) : (
          <PickerDialog item={pending.item} type={type} onClose={() => setPending(null)} />
        ))}
    </div>
  );
}

function FilterSelect({
  value,
  onChange,
  options,
  className,
  labelFor,
}: {
  value: string;
  onChange: (v: string) => void;
  options: string[];
  className?: string;
  labelFor?: (o: string) => string;
}) {
  // Radix disallows empty-string item values, so map "" ↔ "any".
  return (
    <Select value={value || "any"} onValueChange={(v) => onChange(v === "any" ? "" : v)}>
      <SelectTrigger className={className}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={o || "any"} value={o || "any"} className="capitalize">
            {labelFor ? labelFor(o) : o}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}

function ModpackDialog({ item, mc, onClose }: { item: Item; mc: string; onClose: () => void }) {
  const [name, setName] = useState(item.title);
  const install = useInstallModpack();
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Install “{item.title}”</DialogTitle>
        </DialogHeader>
        <div className="space-y-1.5">
          <Label>New instance name</Label>
          <Input value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </div>
        <DialogFooter>
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="default"
            disabled={install.isPending || !name}
            onClick={() =>
              install.mutate(
                { provider: item.provider, id: item.id, mc, name },
                {
                  onSuccess: () => {
                    toast.success(`Modpack installed as “${name}”`);
                    onClose();
                  },
                  onError: (e) => toast.error(String(e)),
                }
              )
            }
          >
            {install.isPending && <Spinner className="text-white" />} Install
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function PickerDialog({ item, type, onClose }: { item: Item; type: string; onClose: () => void }) {
  const { data: servers = [] } = useServers();
  const install = useInstallContent();
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Install “{item.title}” into…</DialogTitle>
        </DialogHeader>
        {servers.length === 0 ? (
          <p className="text-sm text-muted-foreground">No servers yet — create one first, then install content into it.</p>
        ) : (
          <div className="space-y-2">
            {servers.map((v) => (
              <button
                key={v.ID}
                className="flex w-full items-center gap-2.5 rounded-md border border-border px-3.5 py-3 text-left transition-colors hover:border-primary hover:bg-primary/[0.08]"
                onClick={() => {
                  onClose();
                  toast.info(`Installing ${item.title} into ${v.Name}…`);
                  install.mutate(
                    { serverID: v.ID, provider: item.provider, id: item.id, type },
                    {
                      onSuccess: (files) => toast.success(`Installed into ${v.Name}: ${(files ?? []).join(", ")}`),
                      onError: (e) => toast.error(String(e)),
                    }
                  );
                }}
              >
                <span>{v.Name}</span>
                <span className="ml-auto rounded-full bg-white/[0.07] px-2 py-0.5 text-[11px] text-muted-foreground">{v.Type}</span>
                <span className="rounded-full bg-white/[0.07] px-2 py-0.5 text-[11px] text-muted-foreground">MC {v.MCVersion}</span>
              </button>
            ))}
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
