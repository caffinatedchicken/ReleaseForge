# Vendored third-party code

Copied unchanged except for import paths and removed assembly/CPU-feature
files (the pure-Go implementations are used), so the whole signing path is
plain Go that can be read and audited in this repository, and builds work
without network access.

| Directory | Source | Version | Licence |
|---|---|---|---|
| `minisign/` | github.com/aead/minisign (module `aead.dev/minisign`) | v0.3.0 | MIT (`minisign/LICENSE`) |
| `blake2b/`, `scrypt/`, `pbkdf2/` | github.com/golang/crypto (module `golang.org/x/crypto`) | v0.31.0 | BSD-3-Clause (`LICENSE.golang-x-crypto`) |

Changes: import paths rewritten to this module; `blake2b`: AVX/SSE assembly
and `register.go` left out, `blake2b_ref.go` without its build tag (always
the generic code). Both licences are compatible with GPLv3.
