import { useEffect } from "react";
import { Outlet } from "react-router-dom";
import { Sidebar } from "@/widgets/sidebar/Sidebar";
import { DownloadBar } from "@/widgets/download-bar/DownloadBar";
import { useSettings } from "@/entities/system";

export function AppLayout() {
  const { data: settings } = useSettings();

  useEffect(() => {
    document.documentElement.classList.toggle("light", settings?.theme === "light");
  }, [settings?.theme]);

  return (
    <div className="flex h-screen">
      <Sidebar />
      <main className="flex-1 overflow-y-auto px-9 py-7">
        <Outlet />
      </main>
      <DownloadBar />
    </div>
  );
}
