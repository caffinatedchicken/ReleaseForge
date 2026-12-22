**BAWK Release Forge 0.1.0-alpha.1 – step 1: review and sign**

Local release signing for BAWK projects. **GitHub builds. Release Forge verifies. The developer approves.**

Download `forge.exe` and `forge-sign.exe` into the same folder (e.g. `C:\Tools\ReleaseForge`). `forge-candidate.exe` is for CI.

- **forge.exe** – choose an unsigned release candidate (files + `candidate.json` from CI); Forge re-hashes every file, compares with what CI reported, refuses repeats/downgrades, labels CI-reported facts as *not independently verified*, and shows everything before you approve.
- **forge-sign.exe** – the only program that touches a key: asks for the passphrase in its own small window, shows exactly what it signs, signs (minisign / Ed25519) and exits. No network.
- **Make a test key** – try it all with a TEST key; anything it signs is marked TEST and never counts as real.
- **Verify** – check a signed release against a public key and every file's hash.
- This release itself is an unsigned candidate with `candidate.json`: try Forge on Forge.

Not yet: the key ceremony (real BAWK root and release keys), Recovery Center, dashboard, independent builds. **No real keys should be made with this version.**

Not verified on Windows yet.
