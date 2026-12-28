#!/usr/bin/env bash
# Strict resource checks for the Quadlets (infra/systemd/*.container) and Ansible jobs. Every
# long-running container needs a memory ceiling (--memory), an equal --memory-swap and a CPU
# weight (--cpu-shares, never a hard limit); a long-running Go container also needs GOMEMLIMIT,
# 70-80% of its ceiling. A Type=oneshot unit needs --memory and an equal swap. Every
# `podman run` argv list in a playbook or group_vars needs both, and --replace needs --name.
# Usage: infra/scripts/check-resources.sh [repo root]
set -euo pipefail

root="${1:-.}"
cd "$root"

failed=0
fail() {
	echo "resources: $*" >&2
	failed=1
}

# Bytes of a Podman size (512m, 1g: binary units) or a Go size (112MiB, 1GiB).
bytes() {
	awk -v v="$1" 'BEGIN {
		n = v + 0; u = tolower(substr(v, length(n "") + 1)); sub(/i?b$/, "", u)
		m["" ] = 1; m["k"] = 1024; m["m"] = 1048576; m["g"] = 1073741824
		if (!(u in m) || n <= 0) exit 1
		printf "%d\n", n * m[u]
	}'
}

# The start line of every `podman run` argv list with --replace but no --name.
playbook_replaces_without_name() {
	awk '
		function done_list() { if (start && replace && !named) print FILENAME ":" start; start = 0; replace = 0; named = 0 }
		/^ *- podman *$/ { done_list(); pending = NR; indent = index($0, "-"); next }
		pending == NR - 1 && /^ *- run *$/ && index($0, "-") == indent { start = pending; replace = 0; named = 0; pending = 0; next }
		start && index($0, "-") == indent && $0 ~ /^ *- / { if ($0 ~ /--replace/) replace = 1; if ($0 ~ /--name/) named = 1; next }
		start { done_list() }
		END { done_list() }
	' "$1"
}

# The argv lists of a playbook/group_vars that start with "- podman" then "- run" and have no
# --memory, or no --memory-swap equal to it.
playbook_runs() {
	awk '
		function done_list() { if (start && (memory == "" || swap != memory)) print FILENAME ":" start; start = 0 }
		/^ *- podman *$/ { done_list(); pending = NR; indent = index($0, "-"); next }
		pending == NR - 1 && /^ *- run *$/ && index($0, "-") == indent { start = pending; memory = ""; swap = ""; pending = 0; next }
		start && index($0, "-") == indent && $0 ~ /^ *- / {
			if (match($0, /--memory=[^"]+/)) memory = substr($0, RSTART + 9, RLENGTH - 9)
			if (match($0, /--memory-swap=[^"]+/)) swap = substr($0, RSTART + 14, RLENGTH - 14)
			next
		}
		start { done_list() }
		END { done_list() }
	' "$1"
}

# host_vars: print "section|name|value" for the gomemlimit and podman_args maps.
host_vars_values() {
	awk '
		/^gomemlimit:/ { section = "gomemlimit"; next }
		/^podman_args:/ { section = "podman_args"; next }
		/^[^ ]/ { section = "" }
		section != "" && /^  [A-Za-z0-9_]+: / {
			line = $0
			sub(/^  /, "", line)
			name = line; sub(/:.*/, "", name)
			value = line; sub(/^[^:]*: /, "", value)
			print section "|" name "|" value
		}
	' "$1"
}

host_vars_files=(infra/ansible/host_vars/*.yml)
[ "${#host_vars_files[@]}" -gt 0 ] || fail "no infra/ansible/host_vars/*.yml files"

declare -A resources=()

for vars in "${host_vars_files[@]}"; do
	env="$(basename "$vars" .yml)"
	while IFS='|' read -r section key value; do
		resources["$env::$section::$key"]="$value"
	done < <(host_vars_values "$vars")
done

for unit in infra/systemd/*.container; do
	name="$(basename "$unit" .container)"
	text="$(sed -e ':a' -e '/\\$/N; s/\\\n//; ta' "$unit")"

	if grep -Eq -- '--cpus([= ]|$)|--cpu-quota|--cpu-period|^CPUQuota=' <<<"$text"; then
		fail "$unit sets a hard CPU limit; use --cpu-shares (a weight) only"
	fi

	args="$(sed -n 's/^PodmanArgs=//p' <<<"$text" | tr '\n' ' ')"
	limit="$(sed -n 's/^Environment=GOMEMLIMIT=//p' <<<"$text" | tail -n 1)"

	if grep -qx 'Type=oneshot' <<<"$text"; then
		memory="$(grep -Eo -- '--memory=[^ ]+' <<<"$args" | tail -n 1 | cut -d= -f2 || true)"
		swap="$(grep -Eo -- '--memory-swap=[^ ]+' <<<"$args" | tail -n 1 | cut -d= -f2 || true)"
		[ -n "$memory" ] || fail "$unit: a one-shot job needs a memory ceiling (PodmanArgs=--memory=...)"
		[ -z "$memory" ] || [ "$swap" = "$memory" ] ||
			fail "$unit: --memory-swap must equal --memory=$memory"
		continue
	fi

	if ! grep -qx 'Restart=always' <<<"$text"; then
		fail "$unit is neither Type=oneshot nor Restart=always; add it to this check's rules"
		continue
	fi

	if [[ "$args" =~ ^\{\{[[:space:]]*podman_args\.([A-Za-z0-9_]+)[[:space:]]*\}\}[[:space:]]*$ ]]; then
		key="${BASH_REMATCH[1]}"
		[ "$key" = "$name" ] ||
			fail "$unit: PodmanArgs uses podman_args.$key, want podman_args.$name"
	else
		fail "$unit: a long-running container needs PodmanArgs={{ podman_args.<name> }}"
		key="$name"
	fi

	for vars in "${host_vars_files[@]}"; do
		env="$(basename "$vars" .yml)"
		value="${resources["$env::podman_args::$key"]-}"
		[ -n "$value" ] || { fail "$vars: podman_args.$key is missing"; continue; }
		memory="$(grep -Eo -- '--memory=[^ ]+' <<<"$value" | tail -n 1 | cut -d= -f2 || true)"
		swap="$(grep -Eo -- '--memory-swap=[^ ]+' <<<"$value" | tail -n 1 | cut -d= -f2 || true)"
		[ -n "$memory" ] || fail "$vars: podman_args.$key needs --memory"
		[ -z "$memory" ] || [ "$swap" = "$memory" ] ||
			fail "$vars: podman_args.$key needs --memory-swap=$memory"
		grep -Eq -- '--cpu-shares=[0-9]+' <<<"$value" ||
			fail "$vars: podman_args.$key needs --cpu-shares"

		limit_value="$limit"
		if [[ "$limit_value" =~ \{\{[[:space:]]*gomemlimit\.([A-Za-z0-9_]+)[[:space:]]*\}\} ]]; then
			limit_key="${BASH_REMATCH[1]}"
			[ "$limit_key" = "$name" ] ||
				fail "$unit: GOMEMLIMIT uses gomemlimit.$limit_key, want gomemlimit.$name"
			limit_value="${resources["$env::gomemlimit::$limit_key"]-}"
		fi
		if [ -z "$limit_value" ]; then
			fail "$unit: a long-running Go container needs GOMEMLIMIT (Environment=GOMEMLIMIT=...)"
		elif [ -z "$memory" ]; then
			fail "$unit sets GOMEMLIMIT without a memory ceiling"
		elif ! limit_b="$(bytes "$limit_value")" || ! memory_b="$(bytes "$memory")"; then
			fail "$unit: can't read GOMEMLIMIT=$limit_value or --memory=$memory"
		elif [ $((limit_b * 100)) -lt $((memory_b * 70)) ] ||
			[ $((limit_b * 100)) -gt $((memory_b * 80)) ]; then
			fail "$unit: GOMEMLIMIT=$limit_value must be 70-80% of --memory=$memory"
		fi
	done
done

for file in infra/ansible/*.yml infra/ansible/group_vars/*.yml \
	infra/ansible/tasks/*.yml infra/ansible/host_vars/*.yml; do
	[ -e "$file" ] || continue
	if grep -Eq -- '--cpus([= ]|$)|--cpu-quota|--cpu-period' "$file"; then
		fail "$file sets a hard CPU limit; use --cpu-shares (a weight) only"
	fi
	while IFS= read -r run; do
		fail "a podman run job needs a memory ceiling and an equal --memory-swap at $run"
	done < <(playbook_runs "$file")
	while IFS= read -r run; do
		fail "a podman run job with --replace needs --name at $run"
	done < <(playbook_replaces_without_name "$file")
done

[ "$failed" = 0 ] || exit 1
echo "resources: every container and job has its ceilings"
