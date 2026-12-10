import { useState } from "react";
import { useNavigate } from "react-router";
import { useQueryClient } from "@tanstack/react-query";
import {
  startAuthentication,
  type PublicKeyCredentialRequestOptionsJSON,
} from "@simplewebauthn/browser";

import { authLoginBegin, authLoginFinish } from "@/sdk/sdk.gen";
import { errorMessage, useTitle } from "@/lib/util";
import { AuthShell } from "./AuthShell";

export default function Login() {
  useTitle("Sign in");
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();

  async function signIn() {
    setBusy(true);
    setError(undefined);
    try {
      const { data: c } = await authLoginBegin({ throwOnError: true });
      const response = await startAuthentication({
        optionsJSON: c.options as unknown as PublicKeyCredentialRequestOptionsJSON,
      });
      await authLoginFinish({
        throwOnError: true,
        body: {
          ceremonyId: c.ceremonyId,
          response: response as unknown as Record<string, unknown>,
        },
      });
      await qc.invalidateQueries();
      navigate("/admin", { replace: true });
    } catch (err) {
      setError(
        err instanceof Error && err.name === "NotAllowedError"
          ? "Sign-in was cancelled or timed out. Try again."
          : errorMessage(err),
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <AuthShell title="Sign in to edit the site">
      <button type="button" className="btn btn-primary" onClick={signIn} disabled={busy}>
        {busy ? "Waiting for your passkey…" : "Sign in with a passkey"}
      </button>
      {error ? (
        <p role="alert" className="mt-4 text-ember">
          {error}
        </p>
      ) : null}
      <p className="mt-10 text-step--1 text-mist">
        No passkey yet? On the server, run{" "}
        <code className="font-mono">dragonprincess owner enroll</code> and open the link it prints.
      </p>
    </AuthShell>
  );
}
