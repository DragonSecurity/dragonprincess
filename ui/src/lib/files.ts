import type { Media } from "@/sdk/types.gen";

/** Raster images the server accepts (SVG is refused: it can carry script). */
export const IMAGE_ACCEPT = "image/png,image/jpeg,image/webp,image/gif";

/** Documents the server accepts, by content type, as the server stores them. */
export const DOCUMENT_TYPES: Record<string, { ext: string; label: string }> = {
  "application/pdf": { ext: "pdf", label: "PDF" },
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document": {
    ext: "docx",
    label: "Word",
  },
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": {
    ext: "xlsx",
    label: "Excel",
  },
  "application/vnd.openxmlformats-officedocument.presentationml.presentation": {
    ext: "pptx",
    label: "PowerPoint",
  },
  "application/vnd.oasis.opendocument.text": { ext: "odt", label: "OpenDocument text" },
  "application/vnd.oasis.opendocument.spreadsheet": {
    ext: "ods",
    label: "OpenDocument spreadsheet",
  },
  "application/vnd.oasis.opendocument.presentation": {
    ext: "odp",
    label: "OpenDocument presentation",
  },
};

const DOCUMENT_EXTS = Object.values(DOCUMENT_TYPES).map((d) => d.ext);

/** File-picker filter for documents. Extensions as well as types, because
 *  browsers report ODF and Office types unevenly. */
export const DOCUMENT_ACCEPT = [
  ...DOCUMENT_EXTS.map((e) => `.${e}`),
  ...Object.keys(DOCUMENT_TYPES),
].join(",");

export const isImage = (m: Pick<Media, "contentType">) => m.contentType.startsWith("image/");

/** Whether a picked, pasted or dropped file is worth sending. The server
 *  decides for real, from the bytes. */
export const isUploadable = (f: File) =>
  IMAGE_ACCEPT.split(",").includes(f.type) ||
  f.type in DOCUMENT_TYPES ||
  DOCUMENT_EXTS.includes(f.name.split(".").pop()?.toLowerCase() ?? "");

export function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** "Excel, 22 KB" for a stored document. */
export const describe = (m: Pick<Media, "contentType" | "size">) =>
  `${DOCUMENT_TYPES[m.contentType]?.label ?? "File"}, ${formatSize(m.size)}`;
