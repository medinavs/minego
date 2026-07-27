import { createHashRouter } from "react-router-dom";
import { AppLayout } from "./layout/AppLayout";
import { DashboardPage } from "@/pages/dashboard/DashboardPage";
import { BrowsePage } from "@/pages/browse/BrowsePage";
import { SettingsPage } from "@/pages/settings/SettingsPage";
import { ServerPage } from "@/pages/server/ServerPage";

// Hash routing: robust for a Wails-embedded SPA served from a custom scheme.
export const router = createHashRouter([
  {
    path: "/",
    element: <AppLayout />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: "browse", element: <BrowsePage /> },
      { path: "settings", element: <SettingsPage /> },
      { path: "server/:id", element: <ServerPage /> },
    ],
  },
]);
