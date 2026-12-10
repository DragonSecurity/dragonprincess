import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import type { ExperienceInput } from "@/sdk/types.gen";
import {
  adminCreateExperienceMutation,
  adminDeleteExperienceMutation,
  adminGetExperienceOptions,
  adminListExperienceOptions,
  adminUpdateExperienceMutation,
} from "@/sdk/@tanstack/react-query.gen";
import { formatMonth, useTitle } from "@/lib/util";
import { CommaList, LineList, Markdown, Text } from "./fields";
import { AdminHeading, AdminTable, EditorActions, NewLink } from "./shared";

export function ExperienceAdmin() {
  useTitle("Experience · Editor");
  const { data } = useQuery(adminListExperienceOptions());
  return (
    <>
      <AdminHeading action={<NewLink to="/admin/experience/new">Add a role</NewLink>}>
        Experience
      </AdminHeading>
      <AdminTable
        empty="No roles yet. They appear on the CV, newest first."
        rows={data?.items.map((e) => ({
          id: e.id,
          title: `${e.role}, ${e.organization}`,
          href: `/admin/experience/${e.id}`,
          note: `${formatMonth(e.startDate)} to ${formatMonth(e.endDate)}`,
        }))}
      />
    </>
  );
}

const blank: ExperienceInput = {
  organization: "",
  role: "",
  location: "",
  url: "",
  startDate: "",
  summaryMd: "",
  highlights: [],
  stack: [],
  sortOrder: 0,
};

export function ExperienceEditor() {
  const { id = "new" } = useParams();
  const isNew = id === "new";
  const navigate = useNavigate();
  const qc = useQueryClient();
  const existing = useQuery({ ...adminGetExperienceOptions({ path: { id } }), enabled: !isNew });
  const [form, setForm] = useState<ExperienceInput>(blank);
  useTitle(`${form.role || "New role"} · Editor`);

  useEffect(() => {
    if (existing.data) {
      const { id: _i, summaryHtml: _s, createdAt: _c, updatedAt: _u, ...input } = existing.data;
      setForm(input);
    }
  }, [existing.data]);

  const done = () => qc.invalidateQueries();
  const create = useMutation({
    ...adminCreateExperienceMutation(),
    onSuccess: (e) => {
      done();
      navigate(`/admin/experience/${e.id}`, { replace: true });
    },
  });
  const update = useMutation({ ...adminUpdateExperienceMutation(), onSuccess: done });
  const remove = useMutation({
    ...adminDeleteExperienceMutation(),
    onSuccess: () => {
      done();
      navigate("/admin/experience");
    },
  });
  const save = isNew ? create : update;
  const set =
    <K extends keyof ExperienceInput>(k: K) =>
    (v: ExperienceInput[K]) =>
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
      <AdminHeading>{isNew ? "Add a role" : `${form.role}, ${form.organization}`}</AdminHeading>
      <div className="grid gap-6 sm:grid-cols-2">
        <Text label="Role" required value={form.role} onChange={set("role")} />
        <Text
          label="Organization"
          required
          value={form.organization}
          onChange={set("organization")}
        />
        <Text label="Location" value={form.location} onChange={set("location")} />
        <Text label="Organization website" type="url" value={form.url} onChange={set("url")} />
        <Text
          label="Started"
          type="month"
          required
          value={form.startDate}
          onChange={set("startDate")}
        />
        <Text
          label="Ended"
          type="month"
          value={form.endDate ?? ""}
          onChange={(v) => set("endDate")(v || undefined)}
          hint="Leave empty if this is your current role"
        />
      </div>
      <Markdown label="Summary" value={form.summaryMd} onChange={set("summaryMd")} rows={6} />
      <LineList label="Highlights" value={form.highlights} onChange={set("highlights")} />
      <CommaList label="Technologies" value={form.stack} onChange={set("stack")} />
      <EditorActions
        saving={save.isPending}
        saved={save.isSuccess}
        error={save.error ?? remove.error}
        onDelete={isNew ? undefined : () => remove.mutate({ path: { id } })}
        deleteLabel="Delete role"
      />
    </form>
  );
}
