#!/usr/bin/env bash
# Run from the repository root. Checks VERSION holds one semantic version and no other file
# (except dependency manifests and lock files) writes it out.
set -euo pipefail

version="$(<VERSION)"
if [[ "$(wc -l <VERSION)" -ne 1 ]] || ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "check-version.sh: VERSION must be one semantic version on one line (MAJOR.MINOR.PATCH)" >&2
	exit 1
fi

pattern="(^|[^0-9.])v?${version//./\\.}([^0-9.]|$)"
if git grep --untracked -nE "$pattern" -- \
	':!VERSION' ':!go.mod' ':!go.sum' ':!web/package.json' ':!web/bun.lock'; then
	echo "check-version.sh: the lines above write $version; read it from VERSION instead" >&2
	exit 1
fi
