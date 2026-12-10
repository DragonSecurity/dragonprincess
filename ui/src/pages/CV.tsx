import { useQuery } from "@tanstack/react-query";

import { getProfileOptions, listExperienceOptions } from "@/sdk/@tanstack/react-query.gen";
import { ExternalLinks, Html, Loading, PageHeading, Stack } from "@/components/bits";
import { formatMonth, useTitle } from "@/lib/util";

export function CV() {
  useTitle("CV");
  const { data: profile } = useQuery(getProfileOptions());
  const { data, isPending } = useQuery(listExperienceOptions());

  return (
    <>
      <PageHeading lede={profile?.headline}>Curriculum vitae</PageHeading>
      <div className="no-print -mt-6 mb-12 flex flex-wrap gap-x-8 gap-y-2 text-step--1">
        <button type="button" className="text-lilac underline" onClick={() => window.print()}>
          Print or save as PDF
        </button>
        {profile ? <ExternalLinks links={profile.links} /> : null}
      </div>

      <div className="grid gap-16 lg:grid-cols-[minmax(0,68ch)_1fr]">
        <section aria-labelledby="experience">
          <h2 id="experience" className="sr-only">
            Experience
          </h2>
          {isPending ? (
            <Loading />
          ) : (
            // A real sequence, so it gets the timeline: a brass rule with a
            // node per role, current roles filled.
            <ol className="relative border-l border-brass/50">
              {data?.items.map((e) => (
                <li key={e.id} className="relative pb-12 pl-8 last:pb-0">
                  <span
                    aria-hidden
                    className={`absolute top-2 -left-[6px] size-[11px] rounded-full border border-brass ${
                      e.endDate ? "bg-hoard" : "bg-brass"
                    }`}
                  />
                  <p className="text-step--1 text-mist">
                    {formatMonth(e.startDate)} to {formatMonth(e.endDate)}
                    {e.location ? `, ${e.location}` : ""}
                  </p>
                  <h3 className="mt-1 text-step-2">{e.role}</h3>
                  <p className="text-step-0">
                    {e.url ? <a href={e.url}>{e.organization}</a> : e.organization}
                  </p>
                  <Html html={e.summaryHtml} className="prose mt-3" />
                  {e.highlights.length ? (
                    <ul className="mt-3 max-w-[68ch] list-disc space-y-1 pl-5 marker:text-brass">
                      {e.highlights.map((h) => (
                        <li key={h}>{h}</li>
                      ))}
                    </ul>
                  ) : null}
                  <Stack items={e.stack} className="mt-3" />
                </li>
              ))}
            </ol>
          )}
        </section>
        {profile?.skills.length ? (
          <aside aria-label="Skills" className="space-y-5 text-step--1">
            {profile.skills.map((g) => (
              <div key={g.name}>
                <h2 className="font-sans text-step--1 font-semibold">{g.name}</h2>
                <p className="text-mist">{g.items.join(", ")}</p>
              </div>
            ))}
          </aside>
        ) : null}
      </div>
    </>
  );
}
