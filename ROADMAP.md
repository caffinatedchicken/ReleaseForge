# Roadmap

Follows CLUCKIFY `docs/TRUST_ROOT.md` §17.

1. **Step 1 – review, sign, verify, TEST keys** (0.1.0-alpha.1)
2. Key ceremony wizard: root key + release key, key certificate, age-encrypted backups (Filen, manual upload), required recovery test, printable recovery sheet, root key removed from the PC.
3. Key chain in verification (root → certificate → manifest), revocation list, minimum versions.
4. Recovery Center and security dashboard.
5. Independent builds in Windows Sandbox (Go recipe first, MANTRA's C++ recipe later); strict policy per project.
6. Project profiles; candidate.json step in each BAWK project's CI.

## Small items
- Danish translations for messages that come from the core (`internal/release`), e.g. "wrong passphrase or damaged key file" and the review findings (owner test 2026-12-22).
