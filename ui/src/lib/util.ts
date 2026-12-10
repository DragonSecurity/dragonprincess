import { useEffect } from "react";

export const mediaUrl = (id?: string | null) => (id ? `/media/${id}` : undefined);

const dateFmt = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "long",
  year: "numeric",
});
const monthFmt = new Intl.DateTimeFormat("en-GB", { month: "short", year: "numeric" });

export const formatDate = (iso?: string | null) => (iso ? dateFmt.format(new Date(iso)) : "");

/** "2024-03" → "Mar 2024" */
export const formatMonth = (ym?: string | null) => {
  if (!ym) return "Present";
  const [y, m] = ym.split("-").map(Number);
  return monthFmt.format(new Date(y!, (m ?? 1) - 1, 1));
};

/**
 * Keeps document.title right during client-side navigation. The first page
 * load already has the server-rendered title and meta tags.
 */
export function useTitle(title?: string) {
  useEffect(() => {
    if (title) document.title = title;
  }, [title]);
}

/** Pulls a human message out of a Huma problem+json error. */
export function errorMessage(err: unknown): string {
  if (err && typeof err === "object") {
    const e = err as { detail?: string; errors?: { message?: string; location?: string }[] };
    const first = e.errors?.[0];
    if (first?.message)
      return `${e.detail ?? "Invalid"}: ${first.location ?? ""} ${first.message}`.trim();
    if (e.detail) return e.detail;
  }
  return err instanceof Error ? err.message : "Something went wrong";
}
