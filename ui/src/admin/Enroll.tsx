import { useState } from "react";
import { Link } from "react-router";
import {
  startRegistration,
  type PublicKeyCredentialCreationOptionsJSON,
} from "@simplewebauthn/browser";

import { authRegisterBegin, authRegisterFinish } from "@/sdk/sdk.gen";
import { errorMessage, useTitle } from "@/lib/util";
import { AuthShell } from "./AuthShell";

/**
 * Registers a passkey. Used two ways: with the one-time token from
 * `dragonprincess owner enroll` (in the URL fragment), or from the admin's
 * Passkeys page while signed in, where no token is needed.
 */
export async function registerPasskey(name: string, enrollToken?: string) {
  const { data: c } = await authRegisterBegin({ throwOnError: true, body: { enrollToken } });
  const response = await startRegistration({
    optionsJSON: c.options as unknown as PublicKeyCredentialCreationOptionsJSON,
  });
  await authRegisterFinish({
    throwOnError: true,
    body: {
      ceremonyId: c.ceremonyId,
      name,
      response: response as unknown as Record<string, unknown>,
    },
  });
}

// Read once, then drop the token from the address bar and history.
const token = new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "";
if (token) history.replaceState(null, "", window.location.pathname);

export default function Enroll() {
  useTitle("Register a passkey");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState<string>();

  async function enroll(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(undefined);
    try {
      await registerPasskey(name, token);
      setDone(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <AuthShell title="Passkey registered">
        <p className="text-mist">The enrollment link has been used up and won't work again.</p>
        <Link to="/admin/login" className="btn btn-primary mt-6 no-underline">
          Sign in
        </Link>
      </AuthShell>
    );
  }

  if (!token) {
    return (
      <AuthShell title="This link has no enrollment token">
        <p className="text-mist">
          Run <code className="font-mono">dragonprincess owner enroll</code> on the server and open
          the full link it prints, within 15 minutes.
        </p>
      </AuthShell>
    );
  }

  return (
    <AuthShell title="Register a passkey">
      <form onSubmit={enroll} className="grid gap-5">
        <label className="field">
          Name it so you can recognise it later
          <input
            className="input"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="MacBook Touch ID"
            maxLength={60}
          />
        </label>
        <div>
          <button className="btn btn-primary" disabled={busy}>
            {busy ? "Waiting for your device…" : "Register passkey"}
          </button>
        </div>
        {error ? (
          <p role="alert" className="text-ember">
            {error}
          </p>
        ) : null}
      </form>
    </AuthShell>
  );
}
