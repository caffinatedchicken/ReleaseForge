# Step 1 – Windows test checklist (0.1.0-alpha.1)

Put `forge.exe` and `forge-sign.exe` in the same folder, e.g. `C:\Tools\ReleaseForge`.

1. Download all four release files (`forge.exe`, `forge-sign.exe`, `forge-candidate.exe`, `candidate.json`) into a new folder, e.g. `C:\Tools\Test\forge-rc`.
2. Start forge.exe → Choose… that folder → Check. Expect `[OK]` for the three files, INFO lines saying tests are *reported by CI*, "Can be signed".
3. Make a test key… → choose a folder that is **not** a repo or a synced folder (e.g. `C:\Tools\Test\keys`) → the separate signer window asks for a passphrase twice → test key created; the status line says TEST key.
4. Tick approve → Sign… → the signer window shows app, version, seq, files, SHA-256 and TEST warning → enter the passphrase → status "Signed with a TEST key and verified". A `signed` folder appears with three files.
5. Sign again → refused: "already holds a manifest".
6. Verify… → the candidate folder → the `.pub` test key → "Signature and every file verified" (with the TEST warning).
7. Rename `forge-candidate.exe` in the candidate folder (or put an extra file there) → Check → `[ERROR]` missing file (or `[WARN]` not covered by the signature); with an error Sign stays disabled. Rename it back afterwards.
8. Wrong passphrase in the signer three times → it gives up, nothing written.
9. Cancel in the signer → "nothing was signed", no `signed\manifest.json` left behind.
