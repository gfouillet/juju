# Each suite uses its own client store, including on failure or interruption.
setup_fake_controller() {
	JUJU_DATA=$(mktemp -d "${CREDS_DIR}/juju.XXXXXXXX")
	export JUJU_DATA
	unset JUJU_CONTROLLER JUJU_MODEL
	fake_controller_name="ctrl-$(rnd_str)"

	prepare_fake_tools "${CURRENT_DIR}" "${CREDS_DIR}"
}

prepare_fake_tools() {
	local tests_dir=$1 scratch_dir=$2 bin
	if [[ -n ${JUJU_FAKE_TOOLS_DIR:-} ]]; then
		return
	fi
	bin=$(dirname "$(realpath "$(command -v juju)")")
	if cmp -s "${bin}/jujud" "${bin}/fake-provider/jujud"; then
		export JUJU_FAKE_TOOLS_DIR="${bin}/fake-provider"
	else
		export JUJU_FAKE_TOOLS_DIR="${scratch_dir}/fake-tools"
		"${tests_dir}/tools/fake-provider/package-controller.sh" "${bin}" "${JUJU_FAKE_TOOLS_DIR}"
	fi
}

# Used inside a subtest subshell that owns its own controller.
use_dedicated_fake_controller() {
	fake_controller_name=$1
	trap stop_fake_controller EXIT
}

fake_controller_exists() {
	juju controllers --format=json | yq -r '(.controllers // {}) | keys | .[]' | grep -Fxq "${fake_controller_name}"
}

bootstrap_fake_controller() {
	local model=$1 log=$2
	if ! fake_controller_exists; then
		local -a args=()
		if [[ -n ${BOOTSTRAP_ADDITIONAL_ARGS:-} ]]; then
			# Preserve quoted config values in the runner's string option.
			local parsed
			parsed=$(mktemp "${CREDS_DIR}/bootstrap-args.XXXXXXXX")
			python3 -c 'import os, shlex, sys
for arg in shlex.split(sys.argv[1]):
    sys.stdout.buffer.write(os.fsencode(arg) + b"\0")' "${BOOTSTRAP_ADDITIONAL_ARGS}" >"${parsed}" || return 1
			mapfile -d '' -t args <"${parsed}"
			rm -f "${parsed}"
		fi
		juju bootstrap fake "${fake_controller_name}" "${args[@]}" > >(tee "${log}") 2>&1 || return 1
	fi
	export BOOTSTRAPPED_JUJU_CTRL_NAME="${fake_controller_name}"
	export BOOTSTRAPPED_CLOUD=fake BOOTSTRAPPED_CLOUD_REGION=fake/dummy-region
	juju add-model -c "${fake_controller_name}" "${model}"
}

destroy_fake_controller() {
	if [[ $1 != "${fake_controller_name}" ]]; then
		destroy_model "$1" || return 1
	fi
	stop_fake_controller
}

fake_controller_container() {
	local id
	id=$(juju show-controller "${fake_controller_name}" --format=json |
		NAME="${fake_controller_name}" yq -er '.[strenv(NAME)].details.uuid') || {
		echo "Could not resolve UUID of fake controller ${fake_controller_name}" >&2
		return 1
	}
	echo "juju-fake-${id}"
}

stop_fake_controller() {
	if [[ -n ${fake_controller_name:-} ]] && fake_controller_exists; then
		timeout "${DESTROY_TIMEOUT}" juju destroy-controller "${fake_controller_name}" --destroy-all-models --destroy-storage --no-prompt
	fi
}
