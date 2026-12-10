import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import type { PostInput } from "@/sdk/types.gen";
import {
  adminCreatePostMutation,
  adminDeletePostMutation,
  adminGetPostOptions,
  adminListPostsOptions,
  adminUpdatePostMutation,
} from "@/sdk/@tanstack/react-query.gen";
import { useTitle } from "@/lib/util";
import { CommaList, ImagePicker, Markdown, Status, Text } from "./fields";
import { AdminHeading, AdminTable, EditorActions, NewLink } from "./shared";
import { slugify } from "./Projects";

export function PostsAdmin() {
  useTitle("Writing · Editor");
  const { data } = useQuery(adminListPostsOptions());
  return (
    <>
      <AdminHeading action={<NewLink to="/admin/posts/new">New post</NewLink>}>
        Writing
      </AdminHeading>
      <AdminTable
        empty="Nothing written yet."
        rows={data?.items.map((p) => ({
          id: p.id,
          title: p.title,
          href: `/admin/posts/${p.id}`,
          status: p.status,
          date: p.publishedAt,
          note: p.pinned ? " · Pinned" : p.cornerstone ? " · Cornerstone" : "",
        }))}
      />
    </>
  );
}

const blank: PostInput = {
  slug: "",
  title: "",
  summary: "",
  bodyMd: "",
  tags: [],
  status: "draft",
};

/** datetime-local wants "YYYY-MM-DDTHH:mm" in local time. */
const toLocal = (iso?: string | null) => {
  if (!iso) return "";
  const d = new Date(iso);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
};

export function PostEditor() {
  const { id = "new" } = useParams();
  const isNew = id === "new";
  const navigate = useNavigate();
  const qc = useQueryClient();
  const existing = useQuery({ ...adminGetPostOptions({ path: { id } }), enabled: !isNew });
  const [form, setForm] = useState<PostInput>(blank);
  const [slugTouched, setSlugTouched] = useState(!isNew);
  useTitle(`${form.title || "New post"} · Editor`);

  useEffect(() => {
    if (existing.data) {
      const {
        id: _i,
        bodyHtml: _b,
        readingMinutes: _r,
        createdAt: _c,
        updatedAt: _u,
        ...input
      } = existing.data;
      setForm(input);
    }
  }, [existing.data]);

  const done = () => qc.invalidateQueries();
  const create = useMutation({
    ...adminCreatePostMutation(),
    onSuccess: (p) => {
      done();
      navigate(`/admin/posts/${p.id}`, { replace: true });
    },
  });
  const update = useMutation({ ...adminUpdatePostMutation(), onSuccess: done });
  const remove = useMutation({
    ...adminDeletePostMutation(),
    onSuccess: () => {
      done();
      navigate("/admin/posts");
    },
  });
  const save = isNew ? create : update;
  const set =
    <K extends keyof PostInput>(k: K) =>
    (v: PostInput[K]) =>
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
      <AdminHeading>{isNew ? "New post" : form.title}</AdminHeading>
      <Text
        label="Title"
        required
        value={form.title}
        onChange={(v) =>
          setForm((f) => ({ ...f, title: v, slug: slugTouched ? f.slug : slugify(v) }))
        }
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
        hint={`/writing/${form.slug || "…"}`}
      />
      <Text label="Summary" value={form.summary} onChange={set("summary")} maxLength={400} />
      <Markdown label="Post" value={form.bodyMd} onChange={set("bodyMd")} rows={24} />
      <CommaList label="Tags" value={form.tags} onChange={set("tags")} />
      <ImagePicker label="Cover image" value={form.coverMediaId} onChange={set("coverMediaId")} />
      <fieldset className="grid gap-3">
        <legend className="sr-only">Placement</legend>
        <label className="flex items-center gap-2 text-vellum">
          <input
            type="checkbox"
            checked={!!form.cornerstone}
            onChange={(e) => {
              const on = e.target.checked;
              // A pin needs the cornerstone flag; dropping one drops the other.
              setForm((f) => ({ ...f, cornerstone: on, pinned: on && f.pinned }));
            }}
          />
          Cornerstone: list it under "Start here" on the writing page
        </label>
        <label
          className={`flex items-center gap-2 ${form.cornerstone ? "text-vellum" : "text-mist"}`}
        >
          <input
            type="checkbox"
            disabled={!form.cornerstone}
            checked={!!form.pinned}
            onChange={(e) => set("pinned")(e.target.checked)}
          />
          Pin to the landing page
          {form.cornerstone ? null : <span className="text-step--1">(cornerstone posts only)</span>}
        </label>
      </fieldset>
      <Status value={form.status} onChange={set("status")} />
      <Text
        label="Publish date"
        type="datetime-local"
        value={toLocal(form.publishedAt)}
        onChange={(v) => set("publishedAt")(v ? new Date(v).toISOString() : undefined)}
        hint="Leave empty to use the moment you first publish. A future date schedules the post."
      />
      <EditorActions
        saving={save.isPending}
        saved={save.isSuccess}
        error={save.error ?? remove.error}
        onDelete={isNew ? undefined : () => remove.mutate({ path: { id } })}
        deleteLabel="Delete post"
      />
    </form>
  );
}
