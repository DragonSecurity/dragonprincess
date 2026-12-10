import { Navigate, NavLink, Route, Routes, useNavigate } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { authLogoutMutation, authSessionOptions } from "@/sdk/@tanstack/react-query.gen";
import { Loading } from "@/components/bits";
import { ProfileEditor } from "./ProfileEditor";
import { ProjectsAdmin, ProjectEditor } from "./Projects";
import { PostsAdmin, PostEditor } from "./Posts";
import { ExperienceAdmin, ExperienceEditor } from "./Experience";
import { MediaAdmin } from "./Media";
import { PasskeysAdmin } from "./Passkeys";

const sections = [
  { to: "projects", label: "Projects" },
  { to: "posts", label: "Writing" },
  { to: "experience", label: "Experience" },
  { to: "profile", label: "Profile" },
  { to: "media", label: "Images" },
  { to: "passkeys", label: "Passkeys" },
];

export default function Admin() {
  const { data, isPending } = useQuery(authSessionOptions());
  if (isPending) return <Loading />;
  // The server enforces auth on every admin operation; this only decides
  // whether to show the editor or the sign-in page.
  if (!data?.authenticated) return <Navigate to="/admin/login" replace />;

  return (
    <div className="mx-auto grid min-h-dvh max-w-7xl gap-10 px-5 py-6 md:grid-cols-[12rem_1fr] md:px-8">
      <aside className="md:sticky md:top-6 md:self-start">
        <p className="font-display text-step-1">Editor</p>
        <nav aria-label="Admin" className="mt-6">
          <ul className="flex flex-wrap gap-x-5 gap-y-2 md:flex-col">
            {sections.map((s) => (
              <li key={s.to}>
                <NavLink
                  to={`/admin/${s.to}`}
                  className={({ isActive }) =>
                    isActive
                      ? "text-vellum underline decoration-brass decoration-2"
                      : "text-mist no-underline"
                  }
                >
                  {s.label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
        <div className="mt-10 grid justify-items-start gap-2 text-step--1">
          <a href="/" target="_blank" rel="noopener">
            View site
          </a>
          <SignOut />
        </div>
      </aside>
      <main className="min-w-0 pb-24">
        <Routes>
          <Route index element={<Navigate to="/admin/projects" replace />} />
          <Route path="profile" element={<ProfileEditor />} />
          <Route path="projects" element={<ProjectsAdmin />} />
          <Route path="projects/:id" element={<ProjectEditor />} />
          <Route path="posts" element={<PostsAdmin />} />
          <Route path="posts/:id" element={<PostEditor />} />
          <Route path="experience" element={<ExperienceAdmin />} />
          <Route path="experience/:id" element={<ExperienceEditor />} />
          <Route path="media" element={<MediaAdmin />} />
          <Route path="passkeys" element={<PasskeysAdmin />} />
          <Route path="*" element={<Navigate to="/admin/projects" replace />} />
        </Routes>
      </main>
    </div>
  );
}

function SignOut() {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation({
    ...authLogoutMutation(),
    onSuccess: async () => {
      await qc.invalidateQueries();
      navigate("/admin/login");
    },
  });
  return (
    <button type="button" className="text-lilac underline" onClick={() => logout.mutate({})}>
      Sign out
    </button>
  );
}
