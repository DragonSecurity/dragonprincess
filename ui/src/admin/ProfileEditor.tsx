import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import type { ProfileInput } from "@/sdk/types.gen";
import { adminUpdateProfileMutation, getProfileOptions } from "@/sdk/@tanstack/react-query.gen";
import { useTitle } from "@/lib/util";
import { ImagePicker, Markdown, Text } from "./fields";
import { AdminHeading, EditorActions } from "./shared";

/** Links and skill groups are edited as plain text: one per line. */
const linksToText = (l: ProfileInput["links"]) =>
  (l ?? []).map((x) => `${x.label} | ${x.url}`).join("\n");
const textToLinks = (t: string) =>
  t
    .split("\n")
    .map((line) => line.split("|").map((s) => s.trim()))
    .filter(([label, url]) => label && url)
    .map(([label, url]) => ({ label: label!, url: url! }));
const skillsToText = (s: ProfileInput["skills"]) =>
  (s ?? []).map((g) => `${g.name}: ${g.items.join(", ")}`).join("\n");
const textToSkills = (t: string) =>
  t
    .split("\n")
    .map((line) => line.split(":"))
    .filter(([name, items]) => name?.trim() && items)
    .map(([name, items]) => ({
      name: name!.trim(),
      items: items!
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean),
    }));

export function ProfileEditor() {
  useTitle("Profile · Editor");
  const qc = useQueryClient();
  const { data } = useQuery(getProfileOptions());
  const [form, setForm] = useState<ProfileInput>();
  const [links, setLinks] = useState("");
  const [skills, setSkills] = useState("");

  useEffect(() => {
    if (data && !form) {
      const { bioHtml: _b, updatedAt: _u, ...input } = data;
      setForm(input);
      setLinks(linksToText(input.links));
      setSkills(skillsToText(input.skills));
    }
  }, [data, form]);

  const save = useMutation({
    ...adminUpdateProfileMutation(),
    onSuccess: () => qc.invalidateQueries(),
  });
  if (!form) return <p className="text-mist">Loading…</p>;
  const set =
    <K extends keyof ProfileInput>(k: K) =>
    (v: ProfileInput[K]) =>
      setForm((f) => ({ ...f!, [k]: v }));

  return (
    <form
      className="grid max-w-3xl gap-6"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ body: { ...form, links: textToLinks(links), skills: textToSkills(skills) } });
      }}
    >
      <AdminHeading>Profile</AdminHeading>
      <div className="grid gap-6 sm:grid-cols-2">
        <Text label="Name" value={form.name} onChange={set("name")} />
        <Text label="Location" value={form.location} onChange={set("location")} />
      </div>
      <Text
        label="Headline"
        value={form.headline}
        onChange={set("headline")}
        hint="One sentence under your name on the front page and in search results"
      />
      <Text
        label="Availability"
        value={form.availability}
        onChange={set("availability")}
        hint="For example: Open to staff platform roles from March"
      />
      <ImagePicker
        label="Portrait (also the default link-preview image)"
        value={form.avatarMediaId}
        onChange={set("avatarMediaId")}
      />
      <Markdown label="About" value={form.bioMd} onChange={set("bioMd")} rows={12} />
      <label className="field">
        Links
        <textarea
          className="input min-h-28"
          value={links}
          onChange={(e) => setLinks(e.target.value)}
        />
        <span className="text-[0.8rem]">
          One per line, as Label | https://… (mailto: works for email)
        </span>
      </label>
      <label className="field">
        Skills
        <textarea
          className="input min-h-28"
          value={skills}
          onChange={(e) => setSkills(e.target.value)}
        />
        <span className="text-[0.8rem]">One group per line, as Group: skill, skill, skill</span>
      </label>
      <EditorActions saving={save.isPending} saved={save.isSuccess} error={save.error} />
    </form>
  );
}
