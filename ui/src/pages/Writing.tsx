import { Link, useParams, useSearchParams } from "react-router";
import { useQuery } from "@tanstack/react-query";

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
      ) : data?.items.length ? (
        <ul className="max-w-3xl divide-y divide-vault-hi">
          {data.items.map((p) => (
            <li key={p.id} className="py-6">
              <time dateTime={p.publishedAt} className="text-step--1 text-mist">
                {formatDate(p.publishedAt)}
              </time>
              <h2 className="mt-1 text-step-2">
                <Link to={`/writing/${p.slug}`} className="text-vellum">
                  {p.title}
                </Link>
              </h2>
              {p.summary ? <p className="mt-2 max-w-[60ch] text-mist">{p.summary}</p> : null}
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-mist">Nothing published here yet.</p>
      )}
    </>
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
