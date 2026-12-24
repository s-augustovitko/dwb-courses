#!/usr/bin/env bash
# Run from the repository root. Checks every long-running Quadlet gets PodmanArgs from podman_args,
# with --memory and --cpu-shares in each host_vars file and no hard CPU limit.
set -euo pipefail

fail=0
report() {
	echo "check-resources.sh: $*" >&2
	fail=1
}

names=()
for unit in infra/systemd/*.container; do
	grep -qx 'Type=oneshot' "$unit" && continue
	name="$(basename "$unit" .container)"
	names+=("$name")
	grep -qxF "PodmanArgs={{ podman_args.$name }}" "$unit" ||
		report "$unit must say PodmanArgs={{ podman_args.$name }}"
done

for vars in infra/ansible/host_vars/*.yml; do
	for name in "${names[@]}"; do
		grep -Eq "^  $name: .*--memory=[0-9]+[kmg]( |$)" "$vars" ||
			report "$vars: podman_args.$name needs a --memory ceiling"
		grep -Eq "^  $name: .*--cpu-shares=[0-9]+( |$)" "$vars" ||
			report "$vars: podman_args.$name needs a --cpu-shares weight"
	done
done

if grep -rnE -- '--cpus|--cpu-quota|--cpu-period' infra/systemd infra/ansible; then
	report "the lines above set a hard CPU limit; use --cpu-shares only"
fi

exit "$fail"
