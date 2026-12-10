import { useQuery } from "@tanstack/react-query";

import { getBuildInfoOptions } from "@/sdk/@tanstack/react-query.gen";
import type { Provenance } from "@/sdk/types.gen";
import { PageHeading } from "@/components/bits";
import { formatDate, useTitle } from "@/lib/util";

// The build really is a sequence, so it is numbered.
const pipeline = [
  {
    name: "Go structs",
    detail:
      "The content model is a set of Go types. Their struct tags hold the validation rules: slug patterns, http(s)-only links, length limits.",
  },
  {
    name: "Huma operations",
    detail:
      "Every endpoint is a typed Huma operation. Huma validates each request against those tags and derives an OpenAPI 3.1 document from the same code.",
  },
  {
    name: "openapi.json",
    detail:
      "The binary writes the spec to disk. It is committed, so every API change shows up as a reviewable diff.",
  },
  {
    name: "Generated SDK",
    detail:
      "Hey API turns the spec into a typed fetch client plus TanStack Query hooks. CI regenerates it and fails if anything drifted.",
  },
  {
    name: "React UI",
    detail:
      "This page and the CMS admin call only that SDK. Rename a field in Go and the TypeScript build fails until the UI catches up.",
  },
  {
    name: "One binary",
    detail:
      "Vite builds the UI into the Go module, go:embed ships it, and SQLite holds content, images and passkeys in one file.",
  },
];

/**
 * Shown only on release builds made by CI (the server omits provenance
 * otherwise). The page states the claim; the command lets a reader check it
 * against the signed attestation instead of trusting the page.
 */
function SignedBuild({
  provenance,
  commit,
  version,
}: {
  provenance: Provenance;
  commit: string;
  version: string;
}) {
  return (
    <div className="mt-6 flex gap-5 rounded-md border border-brass/70 bg-vault p-5">
      <Seal />
      <div className="min-w-0">
        <p className="font-display text-step-1 text-brass">Signed build</p>
        <p className="mt-2">
          {version} was built by GitHub Actions from commit{" "}
          <a href={provenance.commitUrl} className="font-mono text-[0.95rem]">
            {commit.slice(0, 12)}
          </a>{" "}
          in <a href={provenance.runUrl}>this run</a>, and the image carries a signed build
          provenance attestation. You don't have to take this page's word for it:
        </p>
        <pre className="mt-3 rounded bg-hoard px-3 py-2 font-mono text-[0.85rem] break-all whitespace-pre-wrap text-vellum">
          {provenance.verifyCommand}
        </pre>
      </div>
    </div>
  );
}

/** A wax-seal rosette with a check: brass, because it marks structure, not an action. */
function Seal() {
  const points = Array.from({ length: 16 }, (_, i) => {
    const a = (i * Math.PI) / 8;
    const r = i % 2 ? 19 : 22;
    return `${24 + r * Math.sin(a)},${24 - r * Math.cos(a)}`;
  }).join(" ");
  return (
    <svg viewBox="0 0 48 48" className="size-12 shrink-0 text-brass" aria-hidden>
      <polygon points={points} fill="currentColor" />
      <circle cx="24" cy="24" r="14.5" fill="none" stroke="var(--color-vault)" strokeWidth="1.5" />
      <path
        d="m17 24.5 4.8 4.8L31.5 19.5"
        fill="none"
        stroke="var(--color-vault)"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

export function Colophon() {
  useTitle("How this site is built");
  const { data: build } = useQuery(getBuildInfoOptions());

  return (
    <>
      <PageHeading lede="This site is a small, complete example of how I like to build software: one source of truth, generated contracts, nothing hand-synced.">
        How this site is built
      </PageHeading>

      <ol className="grid max-w-5xl gap-x-10 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
        {pipeline.map((step, i) => (
          <li key={step.name} className="border-t border-brass/60 pt-4">
            <p className="font-display text-step-3 text-brass" aria-hidden>
              {i + 1}
            </p>
            <h2 className="mt-2 font-sans text-step-1 font-semibold">{step.name}</h2>
            <p className="mt-2 text-mist">{step.detail}</p>
          </li>
        ))}
      </ol>

      <div className="mt-20 grid max-w-5xl gap-14 lg:grid-cols-2">
        <section aria-labelledby="running" className="min-w-0">
          <h2 id="running" className="text-step-3">
            Running right now
          </h2>
          {build?.provenance ? (
            <SignedBuild
              provenance={build.provenance}
              commit={build.commit}
              version={build.version}
            />
          ) : null}
          {build ? (
            <dl className="mt-6 grid grid-cols-[auto_minmax(0,1fr)] gap-x-8 gap-y-2">
              <dt className="text-mist">Version</dt>
              <dd>{build.version}</dd>
              {build.commit ? (
                <>
                  <dt className="text-mist">Commit</dt>
                  <dd className="font-mono text-[0.95rem] break-all">
                    {build.commit}
                    {build.modified ? " (with uncommitted changes)" : ""}
                  </dd>
                </>
              ) : null}
              {build.builtAt ? (
                <>
                  <dt className="text-mist">Committed</dt>
                  <dd>{formatDate(build.builtAt)}</dd>
                </>
              ) : null}
              <dt className="text-mist">Go</dt>
              <dd>{build.goVersion}</dd>
              {Object.entries(build.modules).map(([mod, v]) => (
                <div key={mod} className="contents">
                  <dt className="text-mist">{mod}</dt>
                  <dd>{v}</dd>
                </div>
              ))}
            </dl>
          ) : null}
        </section>

        <section aria-labelledby="choices" className="min-w-0">
          <h2 id="choices" className="text-step-3">
            Choices worth explaining
          </h2>
          <ul className="prose mt-6">
            <li>
              Search engines and link previews get real titles and descriptions. Go fills in each
              page's meta tags from the CMS before sending the React shell.
            </li>
            <li>
              The admin has no password to steal. The owner signs in with a passkey, and the first
              one can only be enrolled from the server's own command line.
            </li>
            <li>
              Drafts never leak. Every public query filters on status and publish time inside the
              store, and tests pin that down for the API, the sitemap and RSS.
            </li>
            <li>
              Backups are a single file. The whole site, images included, lives in one SQLite
              database that is replicated and restored as a unit.
            </li>
          </ul>
          <p className="mt-8">
            Read the <a href="/api/docs">API reference</a> or the raw{" "}
            <a href="/api/openapi.json">OpenAPI document</a>.
          </p>
        </section>
      </div>
    </>
  );
}
