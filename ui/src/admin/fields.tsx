import { useState, type ReactNode } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { adminListMediaOptions, adminUploadMediaMutation } from "@/sdk/@tanstack/react-query.gen";
import { IMAGE_ACCEPT, isImage } from "@/lib/files";
import { errorMessage, mediaUrl } from "@/lib/util";

export function Text({
  label,
  value,
  onChange,
  hint,
  ...rest
}: {
  label: string;
  value: string | undefined;
  onChange: (v: string) => void;
  hint?: ReactNode;
} & Omit<React.InputHTMLAttributes<HTMLInputElement>, "value" | "onChange">) {
  return (
    <label className="field">
      {label}
      <input
        className="input"
        value={value ?? ""}
        onChange={(e) => onChange(e.target.value)}
        {...rest}
      />
      {hint ? <span className="text-[0.8rem]">{hint}</span> : null}
    </label>
  );
}

/** A list edited as comma-separated text: "Go, SQLite, React". */
export function CommaList({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string[] | null | undefined;
  onChange: (v: string[]) => void;
}) {
  const [text, setText] = useState((value ?? []).join(", "));
  return (
    <label className="field">
      {label}
      <input
        className="input"
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          onChange(
            e.target.value
              .split(",")
              .map((s) => s.trim())
              .filter(Boolean),
          );
        }}
      />
      <span className="text-[0.8rem]">Separate with commas</span>
    </label>
  );
}

/** One item per line, for highlights. */
export function LineList({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string[] | null | undefined;
  onChange: (v: string[]) => void;
}) {
  const [text, setText] = useState((value ?? []).join("\n"));
  return (
    <label className="field">
      {label}
      <textarea
        className="input min-h-28"
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          onChange(
            e.target.value
              .split("\n")
              .map((s) => s.trim())
              .filter(Boolean),
          );
        }}
      />
      <span className="text-[0.8rem]">One per line</span>
    </label>
  );
}

/** Markdown fields use the CodeMirror editor with a live server-rendered preview. */
export { MarkdownEditor as Markdown } from "./MarkdownEditor";

/** Pick an uploaded image, or upload a new one in place. */
export function ImagePicker({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string | null | undefined;
  onChange: (id: string | undefined) => void;
}) {
  const qc = useQueryClient();
  const { data } = useQuery(adminListMediaOptions());
  const upload = useMutation({
    ...adminUploadMediaMutation(),
    onSuccess: (m) => {
      qc.invalidateQueries();
      onChange(m.id);
    },
  });
  return (
    <div className="field">
      {label}
      <div className="flex flex-wrap items-start gap-4">
        {value ? (
          <img src={mediaUrl(value)} alt="" className="h-24 w-36 rounded-md object-cover" />
        ) : (
          <div className="grid h-24 w-36 place-items-center rounded-md border border-dashed border-vault-hi">
            None
          </div>
        )}
        <div className="grid gap-2">
          <select
            className="input"
            value={value ?? ""}
            onChange={(e) => onChange(e.target.value || undefined)}
          >
            <option value="">No image</option>
            {data?.items.filter(isImage).map((m) => (
              <option key={m.id} value={m.id}>
                {m.alt || m.id.slice(0, 12)}
              </option>
            ))}
          </select>
          <input
            type="file"
            accept={IMAGE_ACCEPT}
            className="text-[0.85rem]"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) upload.mutate({ body: { file, alt: file.name } });
            }}
          />
          {upload.isError ? <span className="text-ember">{errorMessage(upload.error)}</span> : null}
        </div>
      </div>
    </div>
  );
}

export function Status({
  value,
  onChange,
}: {
  value: "draft" | "published";
  onChange: (v: "draft" | "published") => void;
}) {
  return (
    <fieldset className="field">
      <legend className="mb-1">Visibility</legend>
      <div className="flex gap-6 text-vellum">
        {(["draft", "published"] as const).map((s) => (
          <label key={s} className="flex items-center gap-2">
            <input type="radio" checked={value === s} onChange={() => onChange(s)} />
            {s === "draft" ? "Draft, only you can see it" : "Published"}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
