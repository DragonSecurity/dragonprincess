import { defineConfig } from "@hey-api/openapi-ts";

// Generated from the spec the Go binary writes (`go run . generate sdk`).
// Output is committed, never edited: CI regenerates it and fails on drift.
export default defineConfig({
  input: "../docs/openapi.json",
  output: { path: "src/sdk", format: "prettier" },
  plugins: [
    "@hey-api/client-fetch",
    "@hey-api/sdk",
    { name: "@tanstack/react-query", queryOptions: true, queryKeys: true, mutationOptions: true },
  ],
});
