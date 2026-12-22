# BAWK Release Forge

Local release signing for the BAWK Collective's projects (CLUCKIFY,
CluckingFiles, MANTRA, CluckNS, CLUCKBOX, …).

**GitHub builds. Release Forge verifies. The developer approves. BAWK trusts only what can be verified.**

- CI builds and tests an **unsigned candidate** and writes `candidate.json`
  (`forge-candidate`). CI never holds a key.
- On the developer's own PC, **forge.exe** re-hashes the files, compares them
  with what CI reported, refuses repeats and downgrades, and shows
  everything. The developer approves exactly these files.
- **forge-sign.exe** – a small, separate program and the only one that ever
  touches a private key – asks for the passphrase, shows exactly what it
  signs, and writes a minisign signature of the manifest.
- Anyone can verify with Forge or with the standard `minisign` tool.

Design: CLUCKIFY's `docs/TRUST_ROOT.md` and `docs/CLUCKTRUST.md`.

Status: **0.1.0-alpha.1 – step 1 (review, sign, verify, test keys).** No key
ceremony yet – do not create real BAWK keys with this version.

Principles: local-first, no network, no telemetry, no accounts, no custom
cryptography (minisign: Ed25519 over BLAKE2b-512, scrypt-protected keys),
no private keys in repositories, CI or AI tools.

## Dansk

Lokal signering af BAWK-releases. GitHub bygger, Release Forge tjekker, du
godkender. Nøglen rører kun det lille `forge-sign.exe`, og intet netværk.
Status: trin 1 – prøv det med en testnøgle; lav endnu ikke rigtige nøgler.

Licence: GPLv3. Third-party code: see `internal/third_party/README.md`.
