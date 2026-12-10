import type { ReactNode } from "react";
import { Link } from "react-router";

import { errorMessage, formatDate } from "@/lib/util";

export function AdminHeading({ children, action }: { children: ReactNode; action?: ReactNode }) {
  return (
    <div className="mb-8 flex flex-wrap items-baseline justify-between gap-4">
      <h1 className="text-step-3">{children}</h1>
      {action}
    </div>
  );
}

export function NewLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="btn btn-primary no-underline">
      {children}
    </Link>
  );
}

type Row = {
  id: string;
  title: string;
  href: string;
  status?: string;
  date?: string | null;
  note?: string;
};

/** The list screen every collection shares. */
export function AdminTable({ rows, empty }: { rows: Row[] | undefined; empty: ReactNode }) {
  if (!rows) return <p className="text-mist">Loading…</p>;
  if (!rows.length) return <div className="text-mist">{empty}</div>;
  return (
    <ul className="divide-y divide-vault-hi border-y border-vault-hi">
      {rows.map((r) => (
        <li
          key={r.id}
          className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 py-4"
        >
          <Link to={r.href} className="text-step-1 text-vellum">
            {r.title}
          </Link>
          <span className="text-step--1 text-mist">
            {r.status === "draft" ? <span className="text-brass">Draft</span> : null}
            {r.status === "published" && r.date && new Date(r.date) > new Date() ? (
              <span className="text-brass">Scheduled {formatDate(r.date)}</span>
            ) : r.status === "published" ? (
              formatDate(r.date)
            ) : null}
            {r.note}
          </span>
        </li>
      ))}
    </ul>
  );
}

/** Save / delete bar for an editor form. */
export function EditorActions({
  saving,
  saved,
  error,
  onDelete,
  deleteLabel,
}: {
  saving: boolean;
  saved: boolean;
  error: unknown;
  onDelete?: () => void;
  deleteLabel?: string;
}) {
  return (
    <div className="sticky bottom-0 -mx-1 mt-6 flex flex-wrap items-center gap-4 border-t border-vault-hi bg-hoard px-1 py-4">
      <button className="btn btn-primary" disabled={saving}>
        {saving ? "Saving…" : "Save"}
      </button>
      {saved && !error ? <span className="text-mist">Saved</span> : null}
      {error ? (
        <span role="alert" className="text-ember">
          {errorMessage(error)}
        </span>
      ) : null}
      {onDelete ? (
        <button
          type="button"
          className="btn btn-danger ml-auto"
          onClick={() => {
            if (confirm(`${deleteLabel ?? "Delete"}? This can't be undone.`)) onDelete();
          }}
        >
          {deleteLabel ?? "Delete"}
        </button>
      ) : null}
    </div>
  );
}
