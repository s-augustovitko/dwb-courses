#!/usr/bin/env bash
# Usage: infra/scripts/check-deploy-env.sh <stage|prod>. Fails listing the keys missing or empty
# in env/deploy.<env>.env and env/<env>.env; keys commented out in the example files are optional.
set -euo pipefail

missing=0
check() {
	local example="$1" file="$2" key value
	if [[ ! -f "$file" ]]; then
		echo "Missing $file (copy $example)" >&2
		missing=1
		return
	fi
	while IFS= read -r key; do
		value="$(sed -n "s/^$key=//p" "$file" | tail -n 1)"
		value="${value#[\"\']}"
		value="${value%[\"\']}"
		if [[ -z "$value" ]]; then
			echo "$file: $key is missing or empty" >&2
			missing=1
		fi
	done < <(sed -n 's/^\([A-Z_][A-Z0-9_]*\)=.*/\1/p' "$example")
}

check env/deploy.example.env "env/deploy.$1.env"
check env/example.env "env/$1.env"
exit "$missing"
