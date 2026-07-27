import { useEffect, useState } from "react";
import { toast } from "sonner";
import { useSettings, useSetSetting, useSystemInfo } from "@/entities/system";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Label } from "@/shared/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/ui/select";
import { Spinner } from "@/shared/ui/misc";

export function SettingsPage() {
  const { data: settings } = useSettings();
  const { data: sys } = useSystemInfo();
  const setSetting = useSetSetting();

  const [ram, setRam] = useState("2048");
  const [cf, setCf] = useState("");
  const [theme, setTheme] = useState("dark");

  useEffect(() => {
    if (settings) {
      setRam(settings.default_ram || "2048");
      setCf(settings.curseforge_key || "");
      setTheme(settings.theme || "dark");
    }
  }, [settings]);

  async function save() {
    try {
      await Promise.all([
        setSetting.mutateAsync({ key: "default_ram", value: ram }),
        setSetting.mutateAsync({ key: "curseforge_key", value: cf.trim() }),
        setSetting.mutateAsync({ key: "theme", value: theme }),
      ]);
      toast.success("Settings saved");
    } catch (e) {
      toast.error(String(e));
    }
  }

  return (
    <div className="animate-fade-up">
      <h1 className="mb-6 text-[27px] font-bold tracking-tight">Settings</h1>
      <div className="flex max-w-xl flex-col gap-5">
        <div className="space-y-1.5">
          <Label>Default RAM (MB) for new servers</Label>
          <Input type="number" min={512} step={512} value={ram} onChange={(e) => setRam(e.target.value)} />
        </div>

        <div className="space-y-1.5">
          <Label>
            CurseForge API key <span className="opacity-70">(optional — enables CurseForge search)</span>
          </Label>
          <Input value={cf} onChange={(e) => setCf(e.target.value)} placeholder="paste your key from console.curseforge.com" />
        </div>

        <div className="space-y-1.5">
          <Label>Theme</Label>
          <Select value={theme} onValueChange={setTheme}>
            <SelectTrigger className="max-w-48">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="dark">Dark</SelectItem>
              <SelectItem value="light">Light</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-1.5">
          <Label>Data folder</Label>
          <Input readOnly value={sys?.dataDir ?? ""} />
        </div>

        <div>
          <Button variant="default" onClick={save} disabled={setSetting.isPending}>
            {setSetting.isPending && <Spinner className="text-white" />}
            Save settings
          </Button>
        </div>
      </div>
    </div>
  );
}
