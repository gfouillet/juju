#!/usr/bin/env bash
# Package the installed controller for the fake cloud's local agent stream.
set -euo pipefail
bin=$(realpath "${1:?expected a directory containing juju, jujud and juju-metadata}")
out=$(realpath -m "${2:?expected an output directory}")
mkdir -p "$out/tools/released"
version=$("$bin/jujud" version)
# Snapshot the inode so a subsequent install cannot replace a running agent.
staging=$(mktemp -d "$out/.package.XXXXXXXX")
trap 'rm -rf -- "$staging"' EXIT
# Prepare the real controller charm once for this track and architecture.
IFS=. read -r major minor _ <<<"$version"
arch=${version##*-}
charm="juju-controller-$major.$minor-stable-$arch.charm"
if [[ ! -f $out/$charm ]]; then
    "$bin/juju" download juju-controller --channel="$major.$minor/stable" \
        --arch="$arch" --no-progress --filepath="$staging/$charm"
    mv -fT "$staging/$charm" "$out/$charm"
fi
cp --reflink=auto "$bin/jujud" "$staging/jujud"
# The bootstrap guest must be able to restore ownership in its UID map.
tar --owner=0 --group=0 -C "$staging" -cf - jujud | gzip -1 >"$staging/tools.tgz"
mv -fT "$staging/jujud" "$out/jujud"
mv -fT "$staging/tools.tgz" "$out/tools/released/juju-$version.tgz"
"$bin/juju-metadata" generate-agent-binaries -d "$out" --stream released --clean --prevent-fallback
