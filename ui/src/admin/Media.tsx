import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  adminDeleteMediaMutation,
  adminListMediaOptions,
  adminUploadMediaMutation,
} from "@/sdk/@tanstack/react-query.gen";
import { errorMessage, mediaUrl, useTitle } from "@/lib/util";
import { DOCUMENT_ACCEPT, IMAGE_ACCEPT, describe, formatSize, isImage } from "@/lib/files";
import { AdminHeading } from "./shared";

export function MediaAdmin() {
  useTitle("Files · Editor");
  const qc = useQueryClient();
  const { data } = useQuery(adminListMediaOptions());
  const done = () => qc.invalidateQueries();
  const upload = useMutation({ ...adminUploadMediaMutation(), onSuccess: done });
  const remove = useMutation({ ...adminDeleteMediaMutation(), onSuccess: done });
  const images = data?.items.filter(isImage) ?? [];
  const documents = data?.items.filter((m) => !isImage(m)) ?? [];

  const del = (id: string, what: string) => {
    if (confirm(`Delete this ${what}? Anything that uses or links to it will lose it.`))
      remove.mutate({ path: { id } });
  };

  return (
    <>
      <AdminHeading>Files</AdminHeading>
      <form
        className="mb-12 flex flex-wrap items-end gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          const fd = new FormData(e.currentTarget);
          const file = fd.get("file");
          if (file instanceof File && file.size) {
            upload.mutate({ body: { file, alt: String(fd.get("alt") ?? "") } });
            e.currentTarget.reset();
          }
        }}
      >
        <label className="field">
          Image up to 8 MB, or a PDF, Word, Excel, PowerPoint or OpenDocument file up to 32 MB
          <input name="file" type="file" accept={`${IMAGE_ACCEPT},${DOCUMENT_ACCEPT}`} required />
        </label>
        <label className="field min-w-64 flex-1">
          Description for screen readers (images)
          <input name="alt" className="input" maxLength={300} />
        </label>
        <button className="btn btn-primary" disabled={upload.isPending}>
          {upload.isPending ? "Uploading…" : "Upload"}
        </button>
        {upload.isError ? <p className="w-full text-ember">{errorMessage(upload.error)}</p> : null}
        <p className="w-full text-step--1 text-mist">
          Documents with macros, scripts, embedded programs or links that load content from
          elsewhere are refused. Visitors always download them; they never open in the site.
        </p>
      </form>

      <section aria-labelledby="documents" className="mb-14">
        <h2 id="documents" className="mb-4 text-step-2">
          Documents
        </h2>
        {documents.length ? (
          <ul className="max-w-3xl divide-y divide-vault-hi border-y border-vault-hi">
            {documents.map((m) => (
              <li key={m.id} className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-3">
                <a href={mediaUrl(m.id)} className="min-w-0 flex-1 truncate text-vellum">
                  {m.filename || m.id.slice(0, 12)}
                </a>
                <span className="text-step--1 text-mist">{describe(m)}</span>
                <button
                  type="button"
                  className="text-step--1 text-mist hover:text-lilac"
                  onClick={() => void navigator.clipboard.writeText(mediaUrl(m.id) ?? "")}
                >
                  Copy link
                </button>
                <button
                  type="button"
                  className="text-step--1 text-ember underline"
                  onClick={() => del(m.id, "document")}
                >
                  Delete
                </button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-mist">
            No documents yet. Upload one here, or use Attach in any editor.
          </p>
        )}
      </section>

      <section aria-labelledby="images">
        <h2 id="images" className="mb-4 text-step-2">
          Images
        </h2>
        {images.length ? (
          <ul className="grid grid-cols-[repeat(auto-fill,minmax(12rem,1fr))] gap-6">
            {images.map((m) => (
              <li key={m.id} className="text-step--1">
                <img
                  src={mediaUrl(m.id)}
                  alt={m.alt}
                  className="aspect-[4/3] w-full rounded-md object-cover"
                />
                <p className="mt-2 truncate text-vellum">{m.alt || "No description"}</p>
                <p className="text-mist">
                  {formatSize(m.size)}{" "}
                  <button
                    type="button"
                    className="text-ember underline"
                    onClick={() => del(m.id, "image")}
                  >
                    Delete
                  </button>
                </p>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-mist">No images yet.</p>
        )}
      </section>
    </>
  );
}
