import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  adminDeletePasskeyMutation,
  adminListPasskeysOptions,
} from "@/sdk/@tanstack/react-query.gen";
import { errorMessage, formatDate, useTitle } from "@/lib/util";
import { registerPasskey } from "./Enroll";
import { AdminHeading } from "./shared";

export function PasskeysAdmin() {
  useTitle("Passkeys · Editor");
  const qc = useQueryClient();
  const { data } = useQuery(adminListPasskeysOptions());
  const remove = useMutation({
    ...adminDeletePasskeyMutation(),
    onSuccess: () => qc.invalidateQueries(),
  });
  const [name, setName] = useState("");
  const add = useMutation({
    mutationFn: () => registerPasskey(name),
    onSuccess: () => {
      setName("");
      qc.invalidateQueries();
    },
  });

  return (
    <>
      <AdminHeading>Passkeys</AdminHeading>
      <p className="mb-8 max-w-[60ch] text-mist">
        Register a second passkey on another device so losing one doesn't lock you out. If you lose
        all of them, run <code className="font-mono">dragonprincess owner reset</code> on the
        server.
      </p>
      <ul className="mb-10 divide-y divide-vault-hi border-y border-vault-hi">
        {data?.items.map((k) => (
          <li key={k.id} className="flex flex-wrap items-baseline justify-between gap-4 py-4">
            <div>
              <p className="text-step-1">{k.name}</p>
              <p className="text-step--1 text-mist">
                Added {formatDate(k.createdAt)}
                {k.lastUsedAt ? `, last used ${formatDate(k.lastUsedAt)}` : ", never used"}
              </p>
            </div>
            <button
              type="button"
              className="btn btn-danger"
              disabled={(data?.items.length ?? 0) <= 1}
              title={
                (data?.items.length ?? 0) <= 1 ? "You can't remove your only passkey" : undefined
              }
              onClick={() => {
                if (confirm(`Remove "${k.name}"?`)) remove.mutate({ path: { id: k.id } });
              }}
            >
              Remove
            </button>
          </li>
        ))}
      </ul>
      {remove.isError ? <p className="mb-6 text-ember">{errorMessage(remove.error)}</p> : null}
      <form
        className="flex flex-wrap items-end gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <label className="field min-w-64">
          Name for the new passkey
          <input
            className="input"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={60}
          />
        </label>
        <button className="btn btn-primary" disabled={add.isPending}>
          {add.isPending ? "Waiting for your device…" : "Add a passkey"}
        </button>
        {add.isError ? <p className="w-full text-ember">{errorMessage(add.error)}</p> : null}
      </form>
    </>
  );
}
