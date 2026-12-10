import { Link } from "react-router";
import { useQuery } from "@tanstack/react-query";

import {
  getProfileOptions,
  listExperienceOptions,
  listPostsOptions,
  listProjectsOptions,
} from "@/sdk/@tanstack/react-query.gen";
import { ExternalLinks, Html } from "@/components/bits";
import { ProjectRow } from "@/pages/Projects";
import { PostList } from "@/pages/Writing";
import { formatDate } from "@/lib/util";

export function Home() {
  const { data: profile } = useQuery(getProfileOptions());
  const { data: featured } = useQuery(listProjectsOptions({ query: { featured: true } }));
  const { data: pinned } = useQuery(listPostsOptions({ query: { pinned: true } }));
  const { data: latest } = useQuery(listPostsOptions({ query: { limit: 8 } }));
  // Pinned posts already have their own section; keep them out of "Recent".
  const recent = latest?.items.filter((p) => !p.pinned).slice(0, 4);
  const { data: experience } = useQuery(listExperienceOptions());
  const current = experience?.items.find((e) => !e.endDate);

  return (
    <>
      <section className="relative -mx-5 overflow-hidden px-5 pt-10 pb-16 sm:-mx-8 sm:px-8 sm:pt-20 sm:pb-24">
        <div aria-hidden className="scales pointer-events-none absolute inset-0 opacity-[0.09]" />
        <div className="relative">
          <h1 className="text-hero leading-[0.92] tracking-[-0.02em] [overflow-wrap:anywhere] text-vellum">
            {profile?.name || "dragonprincess"}
          </h1>
          {profile?.headline ? (
            <p className="mt-6 max-w-[34ch] font-display text-step-2 text-vellum/90 sm:text-step-3">
              {profile.headline}
            </p>
          ) : null}
          <div className="mt-8 flex flex-wrap gap-x-8 gap-y-2 text-step--1 text-mist">
            {current ? (
              <p>
                {current.role} at{" "}
                {current.url ? (
                  <a href={current.url}>{current.organization}</a>
                ) : (
                  current.organization
                )}
              </p>
            ) : null}
            {profile?.location ? <p>{profile.location}</p> : null}
            {profile?.availability ? <p className="text-vellum">{profile.availability}</p> : null}
          </div>
        </div>
      </section>

      {pinned?.items.length ? (
        <section className="mb-8" aria-labelledby="pinned">
          <div className="mb-2 flex items-baseline justify-between gap-4">
            <h2 id="pinned" className="text-step-3">
              Start here
            </h2>
            <Link to="/writing">All writing</Link>
          </div>
          <PostList posts={pinned.items} heading="h3" />
        </section>
      ) : null}

      <div className="grid gap-16 lg:grid-cols-[minmax(0,68ch)_1fr] lg:gap-20">
        <div>
          <Html html={profile?.bioHtml} />
          {profile?.links.length ? (
            <div className="mt-8">
              <ExternalLinks links={profile.links} />
            </div>
          ) : null}
        </div>
        {profile?.skills.length ? (
          <aside
            aria-label="Skills"
            className="space-y-5 border-l border-brass/40 pl-6 text-step--1"
          >
            {profile.skills.map((g) => (
              <div key={g.name}>
                <h2 className="font-sans text-step--1 font-semibold text-vellum">{g.name}</h2>
                <p className="text-mist">{g.items.join(", ")}</p>
              </div>
            ))}
          </aside>
        ) : null}
      </div>

      {featured?.items.length ? (
        <section className="mt-24" aria-labelledby="featured">
          <div className="mb-6 flex items-baseline justify-between gap-4">
            <h2 id="featured" className="text-step-3">
              Selected work
            </h2>
            <Link to="/projects">All projects</Link>
          </div>
          <ul className="divide-y divide-vault-hi border-y border-vault-hi">
            {featured.items.map((p) => (
              <ProjectRow key={p.id} project={p} />
            ))}
          </ul>
        </section>
      ) : null}

      {recent?.length ? (
        <section className="mt-24" aria-labelledby="recent">
          <div className="mb-6 flex items-baseline justify-between gap-4">
            <h2 id="recent" className="text-step-3">
              Recent writing
            </h2>
            <Link to="/writing">Everything</Link>
          </div>
          <ul className="max-w-3xl space-y-5">
            {recent.map((p) => (
              <li key={p.id} className="flex flex-col gap-x-6 sm:flex-row sm:items-baseline">
                <time dateTime={p.publishedAt} className="shrink-0 text-step--1 text-mist sm:w-40">
                  {formatDate(p.publishedAt)}
                </time>
                <Link to={`/writing/${p.slug}`} className="text-step-1 text-vellum">
                  {p.title}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </>
  );
}
