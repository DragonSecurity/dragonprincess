import { Link, useParams } from "react-router";
import { useQuery } from "@tanstack/react-query";

import type { Project } from "@/sdk/types.gen";
import { getProjectOptions, listProjectsOptions } from "@/sdk/@tanstack/react-query.gen";
import { ExternalLinks, Html, Loading, Missing, PageHeading, Stack } from "@/components/bits";
import { formatDate, mediaUrl, useTitle } from "@/lib/util";

export function ProjectRow({ project: p }: { project: Project }) {
  const cover = mediaUrl(p.coverMediaId);
  return (
    <li className="group relative grid gap-5 py-8 sm:grid-cols-[1fr_16rem] sm:gap-10">
      <div>
        <h3 className="text-step-2">
          <Link
            to={`/projects/${p.slug}`}
            className="text-vellum no-underline after:absolute after:inset-0 group-hover:underline group-hover:decoration-lilac"
          >
            {p.title}
          </Link>
        </h3>
        <p className="mt-2 max-w-[60ch] text-mist">{p.summary}</p>
        <Stack items={p.stack} className="mt-3" />
      </div>
      {cover ? (
        <img
          src={cover}
          alt=""
          loading="lazy"
          className="aspect-[16/10] w-full rounded-md object-cover sm:order-none"
        />
      ) : null}
    </li>
  );
}

export function Projects() {
  useTitle("Projects");
  const { data, isPending } = useQuery(listProjectsOptions());
  return (
    <>
      <PageHeading lede="What I've built, and for most of them, how and why.">Projects</PageHeading>
      {isPending ? (
        <Loading />
      ) : data?.items.length ? (
        <ul className="divide-y divide-vault-hi border-y border-vault-hi">
          {data.items.map((p) => (
            <ProjectRow key={p.id} project={p} />
          ))}
        </ul>
      ) : (
        <p className="text-mist">No projects are published yet.</p>
      )}
    </>
  );
}

export function ProjectDetail() {
  const { slug = "" } = useParams();
  const { data: p, isPending, isError } = useQuery(getProjectOptions({ path: { slug } }));
  useTitle(p?.title);
  if (isPending) return <Loading />;
  if (isError || !p)
    return <Missing what="project" back={{ to: "/projects", label: "See all projects" }} />;

  const cover = mediaUrl(p.coverMediaId);
  return (
    <article>
      <PageHeading lede={p.summary}>{p.title}</PageHeading>
      <div className="-mt-6 mb-12 flex flex-wrap items-baseline gap-x-8 gap-y-3 text-step--1">
        <ExternalLinks
          links={[
            { label: "Live site", url: p.liveUrl },
            { label: "Source", url: p.repoUrl },
          ]}
        />
        {p.publishedAt ? <p className="text-mist">{formatDate(p.publishedAt)}</p> : null}
      </div>
      {cover ? <img src={cover} alt="" className="mb-12 w-full max-w-4xl rounded-md" /> : null}
      <div className="grid gap-16 lg:grid-cols-[minmax(0,68ch)_1fr]">
        <div>
          <Html html={p.bodyHtml} />
          {p.buildHtml ? (
            <section className="mt-16 border-l-2 border-brass pl-6" aria-labelledby="how">
              <h2 id="how" className="mb-4 text-step-2">
                How I built it
              </h2>
              <Html html={p.buildHtml} />
            </section>
          ) : null}
        </div>
        {p.stack.length ? (
          <aside className="text-step--1 lg:pt-1">
            <h2 className="font-sans text-step--1 font-semibold">Built with</h2>
            <ul className="mt-2 space-y-1 text-mist">
              {p.stack.map((s) => (
                <li key={s}>{s}</li>
              ))}
            </ul>
          </aside>
        ) : null}
      </div>
    </article>
  );
}
