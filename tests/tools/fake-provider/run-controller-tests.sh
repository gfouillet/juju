#!/usr/bin/env bash
# Run the 15 workload-free assertions, with a fresh controller
# per suite. The model destroy and status wrappers also contain workload tests.
set -eu
cd "$(dirname "$0")/../.."

provider=${1:-}
case "${provider}" in
fake | lxd) ;;
*) echo "usage: $0 fake|lxd" >&2; exit 2 ;;
esac

# The password test changes the controller admin's credentials.
unset BOOTSTRAP_REUSE_LOCAL BOOTSTRAP_REUSE SKIP_DESTROY

if [[ ${provider} == fake && -z ${JUJU_FAKE_TOOLS_DIR:-} ]]; then
	# All three controllers can use the same immutable bootstrap inputs.
	source ./includes/fake-provider.sh
	scratch=$(mktemp -d)
	trap 'rm -rf -- "${scratch}"' EXIT
	JUJU_DATA="${scratch}/client" prepare_fake_tools "${PWD}" "${scratch}"
fi

run_suite() {
	local suite=$1 wrappers=$2
	shift 2
	RUN_LIST="test_${suite},${wrappers}" RUN_SUBTEST="$(printf '%s\n' "$@")" \
		./main.sh -p "${provider}" "${suite}"
}

run_suite cli test_model_config,test_model_defaults,test_model_constraints \
	run_model_config_cloudinit_userdata run_model_defaults_isomorphic \
	run_model_defaults_cloudinit_userdata run_model_defaults_boolean run_model_constraints
run_suite model test_model_config,test_model_destroy,test_model_status \
	run_model_config run_model_destroy run_empty_model_status
run_suite user test_user_manage,test_user_login_password,test_user_register \
	run_user_grant_revoke run_user_grant_revoke_external run_user_disable_enable \
	run_user_controller_access run_user_remove run_user_change_password run_user_register
