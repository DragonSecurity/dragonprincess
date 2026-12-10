import { Link, useParams, useSearchParams } from "react-router";
import { useQuery } from "@tanstack/react-query";

import type { Post } from "@/sdk/types.gen";
import { getPostOptions, listPostsOptions } from "@/sdk/@tanstack/react-query.gen";
import { Html, Loading, Missing, PageHeading } from "@/components/bits";
import { formatDate, mediaUrl, useTitle } from "@/lib/util";

export function Writing() {
  useTitle("Writing");
  const [params] = useSearchParams();
  const tag = params.get("tag") ?? undefined;
  const { data, isPending } = useQuery(listPostsOptions({ query: { tag } }));
  return (
    <>
      <PageHeading
        lede={
          tag ? (
            <>
              Filed under {tag}. <Link to="/writing">Show everything</Link>
            </>
          ) : (
            <>
              Notes on building and breaking things. Also available as <a href="/rss.xml">RSS</a>.
            </>
          )
        }
      >
        Writing
      </PageHeading>
      {isPending ? (
        <Loading />
      ) : !data?.items.length ? (
        <p className="text-mist">Nothing published here yet.</p>
      ) : tag || !data.items.some((p) => p.cornerstone) ? (
        <PostList posts={data.items} heading="h2" mark />
      ) : (
        <>
          <section aria-labelledby="cornerstone" className="mb-16">
            <h2 id="cornerstone" className="text-step-3">
              Start here
            </h2>
            <p className="mt-2 max-w-[60ch] text-mist">
              The longer pieces the rest of this builds on.
            </p>
            <PostList posts={data.items.filter((p) => p.cornerstone)} heading="h3" />
          </section>
          <section aria-labelledby="all">
            <h2 id="all" className="text-step-3">
              Everything else
            </h2>
            <PostList posts={data.items.filter((p) => !p.cornerstone)} heading="h3" />
          </section>
        </>
      )}
    </>
  );
}

/** A list of posts with date, title and summary. In a mixed list, `mark`
 *  gives cornerstone posts a brass rule so they stand out. */
export function PostList({
  posts,
  heading: H,
  mark = false,
}: {
  posts: Post[];
  heading: "h2" | "h3";
  mark?: boolean;
}) {
  return (
    <ul className="max-w-3xl divide-y divide-vault-hi">
      {posts.map((p) => (
        <li key={p.id} className="py-6">
          <div className={mark && p.cornerstone ? "border-l-2 border-brass pl-4" : undefined}>
            <p className="text-step--1 text-mist">
              <time dateTime={p.publishedAt}>{formatDate(p.publishedAt)}</time>,{" "}
              {p.readingMinutes} min read
            </p>
            <H className="mt-1 text-step-2">
              <Link to={`/writing/${p.slug}`} className="text-vellum">
                {p.title}
              </Link>
            </H>
            {p.summary ? <p className="mt-2 max-w-[60ch] text-mist">{p.summary}</p> : null}
          </div>
        </li>
      ))}
    </ul>
  );
}

export function PostDetail() {
  const { slug = "" } = useParams();
  const { data: p, isPending, isError } = useQuery(getPostOptions({ path: { slug } }));
  useTitle(p?.title);
  if (isPending) return <Loading />;
  if (isError || !p)
    return <Missing what="post" back={{ to: "/writing", label: "See all writing" }} />;

  const cover = mediaUrl(p.coverMediaId);
  return (
    <article className="max-w-[68ch]">
      <header className="pt-8 pb-10 sm:pt-14">
        <p className="text-step--1 text-mist">
          <time dateTime={p.publishedAt}>{formatDate(p.publishedAt)}</time>, {p.readingMinutes} min
          read
        </p>
        <h1 className="mt-3 text-step-4 sm:text-[3.25rem]">{p.title}</h1>
        {p.summary ? <p className="mt-4 text-step-1 text-mist">{p.summary}</p> : null}
      </header>
      {cover ? <img src={cover} alt="" className="mb-10 w-full rounded-md" /> : null}
      <Html html={p.bodyHtml} />
      {p.tags.length ? (
        <p className="mt-14 border-t border-vault-hi pt-6 text-step--1 text-mist">
          Filed under{" "}
          {p.tags.map((t, i) => (
            <span key={t}>
              {i > 0 ? ", " : ""}
              <Link to={`/writing?tag=${encodeURIComponent(t)}`}>{t}</Link>
            </span>
          ))}
        </p>
      ) : null}
    </article>
  );
}
