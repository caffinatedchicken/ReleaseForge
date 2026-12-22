# Rules for AI assistants working on Release Forge

- **Never** generate, request, read, store or print a real private key or
  passphrase. Tests use throwaway keys created inside the test.
- forge.exe must never load a private key, run a candidate, or open a
  network connection. Only forge-sign.exe touches keys; keep it small.
- No custom cryptography; minisign format via the vendored library only.
- Never weaken a refusal (seq rollback, hash mismatch, unencrypted key) to
  make something "work".
- Label CI-reported facts as reported, never as verified.
- Do not claim Windows behaviour is verified without the owner's test.
- New dependencies: vendored with licence and a note in
  internal/third_party/README.md; GPLv3-compatible only.
- Docs in English; the owner communicates in Danish.
