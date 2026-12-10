import type { ReactNode } from "react";
import { Link } from "react-router";

/**
 * CMS markdown, rendered and sanitized by the Go server (bluemonday).
 *
 * The only innerHTML sink in the UI, on purpose: every *Html field comes from
 * internal/markdown.Render, which sanitizes before anything is stored or
 * served (internal/markdown/markdown_test.go, internal/api/api_test.go pin
 * that), and the CSP's script-src 'self' blocks inline script if the
 * sanitizer ever failed. Keep new HTML rendering going through here.
 */
export function Html({ html, className = "prose" }: { html?: string; className?: string }) {
  if (!html) return null;
  // nosemgrep: typescript.react.security.audit.react-dangerouslysetinnerhtml.react-dangerouslysetinnerhtml
  return <div className={className} dangerouslySetInnerHTML={{ __html: html }} />;
}

/** A technology list, written as a sentence rather than a row of pills. */
export function Stack({ items, className = "" }: { items?: string[]; className?: string }) {
  if (!items?.length) return null;
  return <p className={`text-step--1 text-mist ${className}`}>{items.join(", ")}</p>;
}

export function PageHeading({ children, lede }: { children: ReactNode; lede?: ReactNode }) {
  return (
    <div className="mb-12 max-w-3xl pt-8 sm:pt-14">
      <h1 className="text-step-4 sm:text-[3.5rem]">{children}</h1>
      {lede ? <p className="mt-4 max-w-[60ch] text-step-1 text-mist">{lede}</p> : null}
    </div>
  );
}

export function Loading() {
  return (
    <p className="pt-16 text-mist" role="status">
      Loading…
    </p>
  );
}

export function Missing({ what, back }: { what: string; back: { to: string; label: string } }) {
  return (
    <div className="pt-16">
      <h1 className="text-step-3">That {what} isn't here</h1>
      <p className="mt-3 text-mist">
        It may have moved or not be published yet. <Link to={back.to}>{back.label}</Link>
      </p>
    </div>
  );
}

export function ExternalLinks({ links }: { links: { label: string; url?: string }[] }) {
  const shown = links.filter((l) => l.url);
  if (!shown.length) return null;
  return (
    <ul className="flex flex-wrap gap-x-6 gap-y-1">
      {shown.map((l) => (
        <li key={l.label}>
          <a href={l.url} rel="noopener" target="_blank">
            {l.label}
          </a>
        </li>
      ))}
    </ul>
  );
}
