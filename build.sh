#!/usr/bin/env bash
# Builds Release Forge for Windows x64 into dist/. Requires Go 1.24+.
# -trimpath, no cgo, no build id and no VCS stamp: the same commit and Go
# version give the same bytes (the first step toward reproducible builds).
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p dist
common=(-trimpath -buildvcs=false)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build "${common[@]}" -ldflags "-s -w -buildid= -H windowsgui" -o dist/forge.exe ./cmd/forge
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build "${common[@]}" -ldflags "-s -w -buildid= -H windowsgui" -o dist/forge-sign.exe ./cmd/forge-sign
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build "${common[@]}" -ldflags "-s -w -buildid=" -o dist/forge-candidate.exe ./cmd/forge-candidate
echo "Built dist/ (forge.exe, forge-sign.exe, forge-candidate.exe)"
