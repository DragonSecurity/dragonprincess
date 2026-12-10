import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import type { ProjectInput } from "@/sdk/types.gen";
import {
  adminCreateProjectMutation,
  adminDeleteProjectMutation,
  adminGetProjectOptions,
  adminListProjectsOptions,
  adminUpdateProjectMutation,
} from "@/sdk/@tanstack/react-query.gen";
import { useTitle } from "@/lib/util";
import { CommaList, ImagePicker, Markdown, Status, Text } from "./fields";
import { AdminHeading, AdminTable, EditorActions, NewLink } from "./shared";

export function ProjectsAdmin() {
  useTitle("Projects · Editor");
  const { data } = useQuery(adminListProjectsOptions());
  return (
    <>
      <AdminHeading action={<NewLink to="/admin/projects/new">New project</NewLink>}>
        Projects
      </AdminHeading>
      <AdminTable
        empty="No projects yet. Add the one you'd most like a stranger to see."
        rows={data?.items.map((p) => ({
          id: p.id,
          title: p.title,
          href: `/admin/projects/${p.id}`,
          status: p.status,
          date: p.publishedAt,
          note: p.featured ? " · Featured" : "",
        }))}
      />
    </>
  );
}

const blank: ProjectInput = {
  slug: "",
  title: "",
  summary: "",
  bodyMd: "",
  buildMd: "",
  stack: [],
  repoUrl: "",
  liveUrl: "",
  featured: false,
  sortOrder: 0,
  status: "draft",
};

export const slugify = (s: string) =>
  s
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 80);

export function ProjectEditor() {
  const { id = "new" } = useParams();
  const isNew = id === "new";
  const navigate = useNavigate();
  const qc = useQueryClient();
  const existing = useQuery({ ...adminGetProjectOptions({ path: { id } }), enabled: !isNew });
  const [form, setForm] = useState<ProjectInput>(blank);
  const [slugTouched, setSlugTouched] = useState(!isNew);
  useTitle(`${form.title || "New project"} · Editor`);

  useEffect(() => {
    if (existing.data) {
      const {
        id: _i,
        bodyHtml: _b,
        buildHtml: _h,
        createdAt: _c,
        updatedAt: _u,
        ...input
      } = existing.data;
      setForm(input);
    }
  }, [existing.data]);

  const done = () => qc.invalidateQueries();
  const create = useMutation({
    ...adminCreateProjectMutation(),
    onSuccess: (p) => {
      done();
      navigate(`/admin/projects/${p.id}`, { replace: true });
    },
  });
  const update = useMutation({ ...adminUpdateProjectMutation(), onSuccess: done });
  const remove = useMutation({
    ...adminDeleteProjectMutation(),
    onSuccess: () => {
      done();
      navigate("/admin/projects");
    },
  });
  const save = isNew ? create : update;
  const set =
    <K extends keyof ProjectInput>(k: K) =>
    (v: ProjectInput[K]) =>
      setForm((f) => ({ ...f, [k]: v }));

  if (!isNew && existing.isPending) return <p className="text-mist">Loading…</p>;

  return (
    <form
      className="grid max-w-3xl gap-6"
      onSubmit={(e) => {
        e.preventDefault();
        if (isNew) create.mutate({ body: form });
        else update.mutate({ path: { id }, body: form });
      }}
    >
      <AdminHeading>{isNew ? "New project" : form.title}</AdminHeading>
      <Text
        label="Title"
        required
        value={form.title}
        onChange={(v) => {
          setForm((f) => ({ ...f, title: v, slug: slugTouched ? f.slug : slugify(v) }));
        }}
      />
      <Text
        label="Address"
        required
        pattern="[a-z0-9]+(-[a-z0-9]+)*"
        value={form.slug}
        onChange={(v) => {
          setSlugTouched(true);
          set("slug")(v);
        }}
        hint={`/projects/${form.slug || "…"}`}
      />
      <Text
        label="One-line summary"
        value={form.summary}
        onChange={set("summary")}
        maxLength={400}
      />
      <div className="grid gap-6 sm:grid-cols-2">
        <Text label="Live site" type="url" value={form.liveUrl} onChange={set("liveUrl")} />
        <Text label="Source code" type="url" value={form.repoUrl} onChange={set("repoUrl")} />
      </div>
      <CommaList label="Built with" value={form.stack} onChange={set("stack")} />
      <ImagePicker label="Cover image" value={form.coverMediaId} onChange={set("coverMediaId")} />
      <Markdown label="Write-up" value={form.bodyMd} onChange={set("bodyMd")} />
      <Markdown label="How I built it" value={form.buildMd} onChange={set("buildMd")} rows={10} />
      <div className="grid gap-6 sm:grid-cols-2">
        <label className="flex items-center gap-2 text-vellum">
          <input
            type="checkbox"
            checked={form.featured}
            onChange={(e) => set("featured")(e.target.checked)}
          />
          Feature on the front page
        </label>
        <Text
          label="Order (lower comes first)"
          type="number"
          value={String(form.sortOrder)}
          onChange={(v) => set("sortOrder")(Number(v) || 0)}
        />
      </div>
      <Status value={form.status} onChange={set("status")} />
      <EditorActions
        saving={save.isPending}
        saved={save.isSuccess}
        error={save.error ?? remove.error}
        onDelete={isNew ? undefined : () => remove.mutate({ path: { id } })}
        deleteLabel="Delete project"
      />
    </form>
  );
}
