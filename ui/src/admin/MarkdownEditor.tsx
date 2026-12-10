import { useEffect, useId, useRef, useState } from "react";
import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query";
import { EditorSelection, EditorState, type ChangeSpec } from "@codemirror/state";
import { EditorView, keymap, placeholder as placeholderExt } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { markdown, markdownLanguage } from "@codemirror/lang-markdown";
import { tags as t } from "@lezer/highlight";

import { adminPreviewMarkdown, adminUploadMedia } from "@/sdk/sdk.gen";
import { Html } from "@/components/bits";
import { errorMessage, mediaUrl } from "@/lib/util";
import { DOCUMENT_ACCEPT, IMAGE_ACCEPT, describe, isImage, isUploadable } from "@/lib/files";

type Mode = "write" | "split" | "preview";
const MODES: { id: Mode; label: string }[] = [
  { id: "write", label: "Write" },
  { id: "split", label: "Side by side" },
  { id: "preview", label: "Preview" },
];

/**
 * A markdown editor with a live preview. The preview is rendered by the Go
 * server, through the same goldmark + bluemonday pipeline the public site
 * uses, so what you see here is exactly what ships.
 */
export function MarkdownEditor({
  label,
  value,
  onChange,
  rows = 16,
}: {
  label: string;
  value: string | undefined;
  onChange: (v: string) => void;
  rows?: number;
}) {
  const labelId = useId();
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;

  const [mode, setMode] = useState<Mode>(() =>
    window.matchMedia("(min-width: 72rem)").matches ? "split" : "write",
  );
  const [uploadError, setUploadError] = useState<string>();
  const qc = useQueryClient();

  // Debounce what we send for preview: one render per pause, not per key.
  const text = value ?? "";
  const [debounced, setDebounced] = useState(text);
  useEffect(() => {
    const id = setTimeout(() => setDebounced(text), 300);
    return () => clearTimeout(id);
  }, [text]);

  const showPreview = mode !== "write";
  const preview = useQuery({
    queryKey: ["markdown-preview", debounced],
    queryFn: async ({ signal }) =>
      (await adminPreviewMarkdown({ body: { markdown: debounced }, signal, throwOnError: true }))
        .data,
    enabled: showPreview && debounced.trim() !== "",
    placeholderData: keepPreviousData,
    staleTime: Infinity,
  });

  /** Upload images and documents. An image goes in as ![alt](url); a
   *  document as a link with its type and size, e.g. [Job record](url) (Excel, 22 KB). */
  async function uploadFiles(files: File[], at: number) {
    const v = view.current;
    if (!v || files.length === 0) return;
    setUploadError(undefined);
    for (const file of files) {
      const alt = file.name.replace(/\.[^.]+$/, "").replace(/[[\]]/g, "");
      const marker = `[Uploading ${alt}…]()`;
      v.dispatch({ changes: { from: at, insert: marker + "\n" } });
      const swap = (insert: string) => {
        const i = v.state.doc.toString().indexOf(marker);
        if (i >= 0) v.dispatch({ changes: { from: i, to: i + marker.length, insert } });
      };
      try {
        const { data } = await adminUploadMedia({ body: { file, alt }, throwOnError: true });
        swap(
          isImage(data)
            ? `![${alt}](${mediaUrl(data.id)})`
            : `[${alt}](${mediaUrl(data.id)}) (${describe(data)})`,
        );
        qc.invalidateQueries();
      } catch (err) {
        swap("");
        setUploadError(`${file.name}: ${errorMessage(err)}`);
      }
      at = v.state.selection.main.head;
    }
  }
  const uploadRef = useRef(uploadFiles);
  uploadRef.current = uploadFiles;

  useEffect(() => {
    if (!host.current) return;
    const uploadable = (list: FileList | null | undefined) =>
      Array.from(list ?? []).filter(isUploadable);

    const v = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: value ?? "",
        extensions: [
          history(),
          markdown({ base: markdownLanguage }),
          syntaxHighlighting(highlight),
          theme,
          EditorView.lineWrapping,
          placeholderExt("Markdown. Paste or drop an image or document to upload it."),
          EditorView.contentAttributes.of({ "aria-labelledby": labelId }),
          keymap.of([
            { key: "Mod-b", run: (ev) => wrap(ev, "**") },
            { key: "Mod-i", run: (ev) => wrap(ev, "_") },
            { key: "Mod-e", run: (ev) => wrap(ev, "`") },
            { key: "Mod-k", run: link },
            ...historyKeymap,
            ...defaultKeymap,
          ]),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) onChangeRef.current(u.state.doc.toString());
          }),
          EditorView.domEventHandlers({
            paste: (e, ev) => {
              const files = uploadable(e.clipboardData?.files);
              if (!files.length) return false;
              e.preventDefault();
              void uploadRef.current(files, ev.state.selection.main.head);
              return true;
            },
            drop: (e, ev) => {
              const files = uploadable(e.dataTransfer?.files);
              if (!files.length) return false;
              e.preventDefault();
              const pos = ev.posAtCoords({ x: e.clientX, y: e.clientY });
              void uploadRef.current(files, pos ?? ev.state.selection.main.head);
              return true;
            },
          }),
        ],
      }),
    });
    view.current = v;
    return () => {
      v.destroy();
      view.current = null;
    };
    // The editor is created once; later value changes sync below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Accept a value set from outside (a record finishing loading).
  useEffect(() => {
    const v = view.current;
    if (v && (value ?? "") !== v.state.doc.toString()) {
      v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value ?? "" } });
    }
  }, [value]);

  const run = (cmd: (v: EditorView) => boolean) => () => {
    if (view.current) {
      cmd(view.current);
      view.current.focus();
    }
  };
  const imageInput = useRef<HTMLInputElement>(null);
  const docInput = useRef<HTMLInputElement>(null);
  const minHeight = `${rows * 1.6 + 1.5}rem`;

  return (
    <div className="field">
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2">
        <span id={labelId}>{label}</span>
        <div role="group" aria-label={`${label} view`} className="flex gap-1 text-[0.82rem]">
          {MODES.map((m) => (
            <button
              key={m.id}
              type="button"
              aria-pressed={mode === m.id}
              onClick={() => setMode(m.id)}
              className={`rounded px-2 py-0.5 ${
                mode === m.id ? "bg-vault-hi text-vellum" : "text-mist hover:text-lilac"
              } ${m.id === "split" ? "max-lg:hidden" : ""}`}
            >
              {m.label}
            </button>
          ))}
        </div>
      </div>

      <div className="overflow-hidden rounded-md border border-vault-hi focus-within:border-lilac">
        <div
          role="toolbar"
          aria-label={`${label} formatting`}
          className={`flex flex-wrap items-center gap-0.5 border-b border-vault-hi bg-vault px-1.5 py-1 text-[0.85rem] ${
            mode === "preview" ? "hidden" : ""
          }`}
        >
          <Tool title="Bold (⌘B)" onClick={run((v) => wrap(v, "**"))}>
            <b>B</b>
          </Tool>
          <Tool title="Italic (⌘I)" onClick={run((v) => wrap(v, "_"))}>
            <i className="font-serif">I</i>
          </Tool>
          <Tool title="Link (⌘K)" onClick={run(link)}>
            Link
          </Tool>
          <Sep />
          <Tool title="Heading" onClick={run((v) => linePrefix(v, "## "))}>
            H
          </Tool>
          <Tool title="Bulleted list" onClick={run((v) => linePrefix(v, "- "))}>
            List
          </Tool>
          <Tool title="Numbered list" onClick={run((v) => linePrefix(v, "1. "))}>
            1.
          </Tool>
          <Tool title="Quote" onClick={run((v) => linePrefix(v, "> "))}>
            Quote
          </Tool>
          <Sep />
          <Tool title="Inline code (⌘E)" onClick={run((v) => wrap(v, "`"))}>
            <code className="font-mono">{"<>"}</code>
          </Tool>
          <Tool title="Code block" onClick={run(codeBlock)}>
            <code className="font-mono">{"```"}</code>
          </Tool>
          <Tool title="Upload an image" onClick={() => imageInput.current?.click()}>
            Image
          </Tool>
          <Tool
            title="Attach a PDF, Word, Excel, PowerPoint or OpenDocument file"
            onClick={() => docInput.current?.click()}
          >
            Attach
          </Tool>
          {[
            { ref: imageInput, accept: IMAGE_ACCEPT },
            { ref: docInput, accept: DOCUMENT_ACCEPT },
          ].map(({ ref, accept }) => (
            <input
              key={accept}
              ref={ref}
              type="file"
              hidden
              multiple
              accept={accept}
              onChange={(e) => {
                const files = Array.from(e.target.files ?? []);
                e.target.value = "";
                const v = view.current;
                if (v) void uploadFiles(files, v.state.selection.main.head);
              }}
            />
          ))}
        </div>

        <div className={mode === "split" ? "grid lg:grid-cols-2" : ""}>
          <div
            ref={host}
            className={mode === "preview" ? "hidden" : "min-w-0"}
            style={{ minHeight }}
          />
          {showPreview ? (
            <div
              aria-live="polite"
              // A link clicked in the preview must not navigate away from
              // unsaved edits: open it in a new tab instead.
              onClickCapture={(e) => {
                const a = (e.target as HTMLElement).closest("a");
                if (a?.href) {
                  e.preventDefault();
                  window.open(a.href, "_blank", "noopener");
                }
              }}
              aria-busy={preview.isFetching}
              className={`min-w-0 overflow-auto p-5 text-vellum ${
                mode === "split" ? "max-lg:hidden lg:border-l lg:border-vault-hi" : ""
              }`}
              style={{ minHeight, maxHeight: mode === "split" ? "80dvh" : undefined }}
            >
              {text.trim() === "" ? (
                <p className="text-mist">Nothing to preview yet.</p>
              ) : preview.isError ? (
                <p className="text-ember">Preview failed: {errorMessage(preview.error)}</p>
              ) : (
                <Html html={preview.data?.html} />
              )}
            </div>
          ) : null}
        </div>
      </div>

      <span className="text-[0.8rem]">
        {uploadError ? (
          <span className="text-ember">Upload failed. {uploadError}</span>
        ) : (
          "Paste or drop images to upload them. ⌘B bold, ⌘I italic, ⌘K link."
        )}
      </span>
    </div>
  );
}

function Tool({
  title,
  onClick,
  children,
}: {
  title: string;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      title={title}
      aria-label={title}
      onMouseDown={(e) => e.preventDefault()} // keep the editor's selection
      onClick={onClick}
      className="min-w-8 rounded px-2 py-1 text-mist hover:bg-vault-hi hover:text-vellum"
    >
      {children}
    </button>
  );
}

const Sep = () => <span aria-hidden className="mx-1 h-4 w-px bg-vault-hi" />;

/** Wrap each selection in a marker, or unwrap it if it is already wrapped. */
function wrap(v: EditorView, mark: string): boolean {
  const { state } = v;
  const n = mark.length;
  v.dispatch(
    state.changeByRange((r) => {
      const before = state.sliceDoc(r.from - n, r.from);
      const after = state.sliceDoc(r.to, r.to + n);
      if (before === mark && after === mark) {
        return {
          changes: [
            { from: r.from - n, to: r.from },
            { from: r.to, to: r.to + n },
          ],
          range: EditorSelection.range(r.from - n, r.to - n),
        };
      }
      return {
        changes: [
          { from: r.from, insert: mark },
          { from: r.to, insert: mark },
        ],
        range: EditorSelection.range(r.from + n, r.to + n),
      };
    }),
  );
  return true;
}

/** [selection](url), with "url" selected so it can be typed over. */
function link(v: EditorView): boolean {
  const { state } = v;
  v.dispatch(
    state.changeByRange((r) => {
      const text = state.sliceDoc(r.from, r.to) || "text";
      const insert = `[${text}](url)`;
      const urlAt = r.from + text.length + 3;
      return {
        changes: { from: r.from, to: r.to, insert },
        range: EditorSelection.range(urlAt, urlAt + 3),
      };
    }),
  );
  return true;
}

/** Toggle a prefix on every line the selection touches. */
function linePrefix(v: EditorView, prefix: string): boolean {
  const { state } = v;
  const changes: ChangeSpec[] = [];
  const seen = new Set<number>();
  for (const r of state.selection.ranges) {
    for (let pos = r.from; pos <= r.to;) {
      const line = state.doc.lineAt(pos);
      if (!seen.has(line.number)) {
        seen.add(line.number);
        changes.push(
          line.text.startsWith(prefix)
            ? { from: line.from, to: line.from + prefix.length }
            : { from: line.from, insert: prefix },
        );
      }
      pos = line.to + 1;
    }
  }
  v.dispatch({ changes });
  return true;
}

function codeBlock(v: EditorView): boolean {
  const { state } = v;
  v.dispatch(
    state.changeByRange((r) => {
      const body = state.sliceDoc(r.from, r.to);
      const lead = r.from > 0 && state.sliceDoc(r.from - 1, r.from) !== "\n" ? "\n" : "";
      const insert = `${lead}\`\`\`\n${body}\n\`\`\`\n`;
      const start = r.from + lead.length + 4;
      return {
        changes: { from: r.from, to: r.to, insert },
        range: EditorSelection.range(start, start + body.length),
      };
    }),
  );
  return true;
}

// Brass marks the markdown syntax itself (structure); lilac stays reserved for
// things you can click, so nothing in the editor text uses it.
const highlight = HighlightStyle.define([
  { tag: t.heading, color: "var(--color-vellum)", fontWeight: "700" },
  { tag: t.heading1, fontSize: "1.15em" },
  { tag: t.strong, fontWeight: "700", color: "var(--color-vellum)" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through" },
  { tag: [t.processingInstruction, t.meta, t.contentSeparator], color: "var(--color-brass)" },
  { tag: [t.link, t.url], color: "var(--color-mist)", textDecoration: "underline" },
  { tag: t.quote, color: "var(--color-mist)", fontStyle: "italic" },
  { tag: t.monospace, color: "#d9c58f" },
  { tag: t.list, color: "var(--color-vellum)" },
]);

const theme = EditorView.theme(
  {
    "&": { color: "var(--color-vellum)", backgroundColor: "var(--color-hoard)", height: "100%" },
    "&.cm-focused": { outline: "none" },
    ".cm-scroller": {
      fontFamily: "var(--font-mono)",
      fontSize: "0.92rem",
      lineHeight: "1.6",
      maxHeight: "80dvh",
    },
    ".cm-content": { padding: "1rem 1.1rem", caretColor: "var(--color-lilac)" },
    ".cm-cursor": { borderLeftColor: "var(--color-lilac)" },
    "&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection": {
      backgroundColor: "color-mix(in oklab, var(--color-lilac) 28%, transparent) !important",
    },
    ".cm-placeholder": { color: "var(--color-mist)", opacity: "0.7" },
  },
  { dark: true },
);
