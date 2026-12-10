import { createBrowserRouter } from "react-router";

import { SiteLayout } from "@/components/SiteLayout";
import { Home } from "@/pages/Home";
import { Projects, ProjectDetail } from "@/pages/Projects";
import { Writing, PostDetail } from "@/pages/Writing";
import { CV } from "@/pages/CV";
import { Colophon } from "@/pages/Colophon";
import { NotFound } from "@/pages/NotFound";
import type { ComponentType } from "react";

// The admin is code-split: visitors never download the CMS editor.
const admin = (load: () => Promise<{ default: ComponentType }>) => ({
  lazy: async () => ({ Component: (await load()).default }),
});

export const router = createBrowserRouter([
  {
    Component: SiteLayout,
    children: [
      { index: true, Component: Home },
      { path: "projects", Component: Projects },
      { path: "projects/:slug", Component: ProjectDetail },
      { path: "writing", Component: Writing },
      { path: "writing/:slug", Component: PostDetail },
      { path: "cv", Component: CV },
      { path: "colophon", Component: Colophon },
      { path: "*", Component: NotFound },
    ],
  },
  { path: "admin/login", ...admin(() => import("@/admin/Login")) },
  { path: "admin/enroll", ...admin(() => import("@/admin/Enroll")) },
  { path: "admin/*", ...admin(() => import("@/admin/Admin")) },
]);
