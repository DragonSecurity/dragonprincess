import type { ReactNode } from "react";
import { Link } from "react-router";

export function AuthShell({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="relative min-h-dvh overflow-hidden px-6">
      <div aria-hidden className="scales pointer-events-none absolute inset-0 opacity-[0.06]" />
      <main className="relative mx-auto max-w-md pt-[18vh]">
        <Link to="/" reloadDocument className="text-step--1 text-mist">
          Back to the site
        </Link>
        <h1 className="mt-4 mb-8 text-step-3">{title}</h1>
        {children}
      </main>
    </div>
  );
}
