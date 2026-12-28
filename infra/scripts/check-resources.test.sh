#!/usr/bin/env bash
# Fixtures for check-resources.sh: one passing tree and the rules it must reject.
# Usage: infra/scripts/check-resources.test.sh
set -euo pipefail

root="$(mktemp -d)"
trap 'rm -rf "$root"' EXIT
checker="$PWD/infra/scripts/check-resources.sh"

make_tree() {
	local dir="$1"
	mkdir -p "$dir/infra/systemd" "$dir/infra/ansible/host_vars" "$dir/infra/ansible/group_vars"
	cat >"$dir/infra/systemd/api.container" <<'EOF'
[Container]
PodmanArgs={{ podman_args.api }}
Environment=GOMEMLIMIT={{ gomemlimit.api }}
[Service]
Restart=always
EOF
	cat >"$dir/infra/systemd/migrate.container" <<'EOF'
[Container]
PodmanArgs=--memory=128m --memory-swap=128m
[Service]
Type=oneshot
EOF
	for env in stage prod; do
		cat >"$dir/infra/ansible/host_vars/$env.yml" <<'EOF'
gomemlimit:
  api: 176MiB
  caddy: 96MiB
podman_args:
  api: --memory=224m --memory-swap=224m --cpu-shares=2048
  caddy: --memory=128m --memory-swap=128m --cpu-shares=1024
EOF
	done
	cat >"$dir/infra/ansible/group_vars/all.yml" <<'EOF'
litestream_run:
  - podman
  - run
  - --memory=256m
  - --memory-swap=256m
EOF
	cat >"$dir/infra/ansible/play.yml" <<'EOF'
tasks:
  - name: job
    ansible.builtin.command:
      argv:
        - podman
        - run
        - --rm
        - --memory=256m
        - --memory-swap=256m
        - image
EOF
}

expect() {
	local name="$1" want="$2" dir="$3" status=0
	"$checker" "$dir" >/dev/null 2>&1 || status=$?
	if { [ "$want" = pass ] && [ "$status" -ne 0 ]; } || { [ "$want" = fail ] && [ "$status" -eq 0 ]; }; then
		echo "check-resources.test.sh: $name: got status $status, want $want" >&2
		exit 1
	fi
	echo "ok: $name"
}

new_case() {
	local dir
	dir="$(mktemp -d "$root/case.XXXXXX")"
	make_tree "$dir"
	printf '%s' "$dir"
}

d="$(new_case)"
expect "valid tree" pass "$d"

d="$(new_case)"
perl -pi -e 's/ --memory-swap=224m//' "$d/infra/ansible/host_vars/stage.yml"
expect "missing memory-swap" fail "$d"

d="$(new_case)"
perl -pi -e 's/--memory-swap=224m/--memory-swap=256m/' "$d/infra/ansible/host_vars/prod.yml"
expect "swap mismatch" fail "$d"

d="$(new_case)"
perl -pi -e 's/--cpu-shares=2048/--cpus=2/' "$d/infra/ansible/host_vars/stage.yml"
expect "hard CPU limit" fail "$d"

d="$(new_case)"
perl -pi -e 's/--cpu-shares=2048/--cpu-shares=2048 --cpus=2/' "$d/infra/ansible/host_vars/stage.yml"
expect "hard CPU limit next to a CPU weight" fail "$d"

d="$(new_case)"
perl -ni -e 'print unless /GOMEMLIMIT/' "$d/infra/systemd/api.container"
expect "missing GOMEMLIMIT" fail "$d"

d="$(new_case)"
perl -pi -e 's/api: 176MiB/api: 200MiB/' "$d/infra/ansible/host_vars/stage.yml"
expect "GOMEMLIMIT above 80%" fail "$d"

d="$(new_case)"
perl -pi -e 's/api: 176MiB/api: 140MiB/' "$d/infra/ansible/host_vars/stage.yml"
expect "GOMEMLIMIT below 70%" fail "$d"

d="$(new_case)"
perl -pi -e 's/PodmanArgs=\{\{ podman_args.api \}\}/PodmanArgs={{ podman_args.caddy }}/; s/Environment=GOMEMLIMIT=\{\{ gomemlimit.api \}\}/Environment=GOMEMLIMIT={{ gomemlimit.caddy }}/' "$d/infra/systemd/api.container"
expect "podman_args and gomemlimit under another name" fail "$d"

d="$(new_case)"
perl -pi -e 's/PodmanArgs=--memory=128m --memory-swap=128m/PodmanArgs=--rm/' "$d/infra/systemd/migrate.container"
expect "one-shot without memory" fail "$d"

d="$(new_case)"
perl -pi -e 's/--memory-swap=128m/--memory-swap=64m/' "$d/infra/systemd/migrate.container"
expect "one-shot swap mismatch" fail "$d"

d="$(new_case)"
perl -ni -e 'print unless /api:/' "$d/infra/ansible/host_vars/prod.yml"
expect "missing podman_args entry" fail "$d"

d="$(new_case)"
perl -ni -e 'print unless /--memory-swap/' "$d/infra/ansible/play.yml"
expect "playbook run without swap" fail "$d"

d="$(new_case)"
perl -pi -e 's/--rm/--rm\n        - --replace/' "$d/infra/ansible/play.yml"
expect "replace without name" fail "$d"

d="$(new_case)"
perl -ni -e 'print unless /Restart=always/' "$d/infra/systemd/api.container"
expect "unit neither oneshot nor restart" fail "$d"

echo "check-resources.test.sh: all checks passed"
