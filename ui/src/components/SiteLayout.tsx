import { NavLink, Link, Outlet, ScrollRestoration } from "react-router";
import { useQuery } from "@tanstack/react-query";

import { getBuildInfoOptions, getProfileOptions } from "@/sdk/@tanstack/react-query.gen";

// Go may render the home and writing pages from a theme (DP_THEME), so links to
// them load the page from the server instead of routing in the browser.
const nav = [
  { to: "/projects", label: "Projects" },
  { to: "/writing", label: "Writing", reload: true },
  { to: "/cv", label: "CV" },
  { to: "/colophon", label: "Colophon" },
];

export function SiteLayout() {
  const { data: profile } = useQuery(getProfileOptions());
  return (
    <div className="mx-auto flex min-h-dvh max-w-6xl flex-col px-5 sm:px-8">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:bg-vault focus:p-2"
      >
        Skip to content
      </a>
      <header className="flex flex-wrap items-baseline justify-between gap-x-8 gap-y-2 py-6">
        <Link to="/" reloadDocument className="font-display text-step-1 text-vellum no-underline">
          {profile?.name || "dragonprincess"}
        </Link>
        <nav aria-label="Main">
          <ul className="flex flex-wrap gap-x-5 gap-y-1 text-step--1">
            {nav.map((n) => (
              <li key={n.to}>
                <NavLink
                  to={n.to}
                  reloadDocument={n.reload}
                  className={({ isActive }) =>
                    isActive
                      ? "text-vellum underline decoration-brass decoration-2"
                      : "text-mist no-underline hover:text-vellum"
                  }
                >
                  {n.label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
      </header>
      <main id="main" className="flex-1 pb-24">
        <Outlet />
      </main>
      <Footer name={profile?.name} />
      <ScrollRestoration />
    </div>
  );
}

function Footer({ name }: { name?: string }) {
  const { data: build } = useQuery(getBuildInfoOptions());
  const commit = build?.commit?.slice(0, 7);
  return (
    <footer className="flex flex-wrap justify-between gap-4 border-t border-vault-hi py-8 text-step--1 text-mist">
      <p>
        © {new Date().getFullYear()} {name}
      </p>
      <p>
        Served by one Go binary
        {commit ? (
          <>
            {" "}
            built from{" "}
            <Link to="/colophon" className="text-mist">
              {commit}
              {build?.modified ? "+dirty" : ""}
            </Link>
          </>
        ) : null}
        . <Link to="/colophon">How it's built</Link>
      </p>
    </footer>
  );
}
