import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  adminDeleteMediaMutation,
  adminListMediaOptions,
  adminUploadMediaMutation,
} from "@/sdk/@tanstack/react-query.gen";
import { errorMessage, mediaUrl, useTitle } from "@/lib/util";
import { AdminHeading } from "./shared";

export function MediaAdmin() {
  useTitle("Images · Editor");
  const qc = useQueryClient();
  const { data } = useQuery(adminListMediaOptions());
  const done = () => qc.invalidateQueries();
  const upload = useMutation({ ...adminUploadMediaMutation(), onSuccess: done });
  const remove = useMutation({ ...adminDeleteMediaMutation(), onSuccess: done });

  return (
    <>
      <AdminHeading>Images</AdminHeading>
      <form
        className="mb-10 flex flex-wrap items-end gap-4"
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
          Image (PNG, JPEG, WebP or GIF, up to 8 MiB)
          <input
            name="file"
            type="file"
            accept="image/png,image/jpeg,image/webp,image/gif"
            required
          />
        </label>
        <label className="field min-w-64 flex-1">
          Description for screen readers
          <input name="alt" className="input" maxLength={300} />
        </label>
        <button className="btn btn-primary" disabled={upload.isPending}>
          {upload.isPending ? "Uploading…" : "Upload"}
        </button>
        {upload.isError ? <p className="w-full text-ember">{errorMessage(upload.error)}</p> : null}
      </form>

      {data?.items.length ? (
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(12rem,1fr))] gap-6">
          {data.items.map((m) => (
            <li key={m.id} className="text-step--1">
              <img
                src={mediaUrl(m.id)}
                alt={m.alt}
                className="aspect-[4/3] w-full rounded-md object-cover"
              />
              <p className="mt-2 truncate text-vellum">{m.alt || "No description"}</p>
              <p className="text-mist">
                {(m.size / 1024).toFixed(0)} KiB ·{" "}
                <button
                  type="button"
                  className="text-ember underline"
                  onClick={() => {
                    if (confirm("Delete this image? Anything using it loses its picture."))
                      remove.mutate({ path: { id: m.id } });
                  }}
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
    </>
  );
}
