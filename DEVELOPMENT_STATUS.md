# Development status

## 0.1.0-alpha.1 – step 1 (2026-12-22)
- `internal/release`: candidate.json (strict), review (re-hash, size, extra files, seq rollback, CI facts labelled as reported), manifest (bawk-manifest/1, stable bytes, trusted comment), sign (refuses unencrypted keys and manifests naming another key id), export (never overwrites), verify (signature, signed comment, key id, every file), TEST keys.
- `internal/state`: highest signed seq per app (TEST signatures never count), TEST key ids, last paths – in %APPDATA%\ReleaseForge.
- `internal/third_party`: aead minisign v0.3.0 (MIT) and golang.org/x/crypto v0.31.0 blake2b/scrypt/pbkdf2 (BSD-3), pure Go, vendored; upstream tests pass, incl. signatures made by the reference minisign tool.
- `cmd/forge` (window), `cmd/forge-sign` (signer, separate process), `cmd/forge-candidate` (CI).
- CI publishes Forge's own release as an unsigned candidate with candidate.json – Forge can be tried on itself.
- Tests: full cycle, tampered file/manifest, wrong key, repeat/downgrade, changed file after CI, extra files, validation, foreign manifest, unencrypted key.
- **Verified on Windows by the owner (2026-12-22): all nine steps of docs/TEST_STEP1.md passed.**
  1-4: Forge's own CI candidate checked, TEST key created in the signer window, candidate signed, automatic verification after signing (signature OK, TEST warning, all three files match), files written to `signed\`.
  5: signing again refused - "already holds a manifest, Forge never overwrites".
  6: renamed forge-candidate.exe -> [ERROR] missing file, signing blocked; the renamed copy reported as [WARN] not covered by the signature; earlier TEST signature correctly not counted for rollback.
  7: CI facts shown as reported, not verified.
  8: wrong passphrase -> same message for wrong passphrase or damaged key, "try again (2 left)"; third wrong attempt closes the signer; nothing written.
  9: Cancel in the signer -> "Signing cancelled - nothing was signed"; no manifest left behind.
- First reproducibility observation: two local builds are bit-identical; CI's build differed from the local one because CI used Go 1.24.13 and the sandbox Go 1.24.7. The workflow now pins Go 1.24.13 – an independent build must use exactly that version to match.
