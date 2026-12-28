#!/usr/bin/env bash
# Downloads ldh, which packs and signs the web app, to bin/. For the 64-bit Linux machines of GitHub Actions.
set -euo pipefail
cd "$(dirname "$0")/.."

version=v0.1.0-beta.18
file=ldh-linux-amd64
mkdir -p bin
gh release download "$version" --repo LazyDroidHost/lazy-droid-hosting --pattern "$file" --pattern SHA256SUMS.txt --dir bin --clobber
(cd bin && grep " $file\$" SHA256SUMS.txt | sha256sum --check)
mv "bin/$file" bin/ldh
chmod +x bin/ldh
