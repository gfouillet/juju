#!/usr/bin/env bash
# Run the additional CI cases approved for the in-memory provider.
set -euo pipefail
cd "$(dirname "$0")/../.."

scratch=$(mktemp -d)
trap 'rm -rf -- "${scratch}"' EXIT
source includes/fake-provider.sh
JUJU_DATA="${scratch}/client" prepare_fake_tools "${PWD}" "${scratch}"

run_suite() {
	local suite=$1 wrappers=$2 name
	shift 2
	RUN_LIST="test_${suite},${wrappers}" RUN_SUBTEST="$(printf '%s\n' "$@")" \
		./main.sh -p fake "${suite}" | tee "${scratch}/${suite}.log"
	# A skipped subtest can leave the suite exit status at zero.
	for name in "$@"; do
		name=${name#run_}
		if ! grep -Fq "] Success: ${name//_/ } (" "${scratch}/${suite}.log"; then
			echo "Missing success for ${suite}/run_${name}" >&2
			return 1
		fi
	done
}

run_suite agents test_charmrevisionupdater \
	run_charmhub_charmrevisionupdater

run_suite authorized_keys test_bootstrap_authorized_keys \
	run_bootstrap_authorized_keys_loaded \
	run_bootstrap_authorized_keys_default

run_suite charmhub test_charmhub_download \
	run_charmhub_download

run_suite cli test_block_commands,test_model_defaults \
	run_block_destroy_model \
	run_block_remove_object \
	run_block_all \
	run_model_defaults_region_aws

run_suite cmr test_offer_find_non_admin,test_offer_find_external_user,test_offer_permissions \
	run_offer_find_non_admin \
	run_offer_find_external_user \
	run_offer_permissions

run_suite constraints test_constraints_model \
	run_constraints_model_bootstrap

run_suite controller test_metrics,test_query_tracing \
	run_metrics \
	run_query_tracing_enabled \
	run_query_tracing_threshold

run_suite credential test_controller_credentials \
	run_controller_credentials

run_suite deploy test_deploy_bundles,test_deploy_charms,test_deploy_default_series,test_deploy_revision \
	run_deploy_bundle_overlay \
	run_deploy_bundle_overlay_with_image_id_on_base_bundle \
	run_deploy_bundle_overlay_with_image_id_no_base \
	run_deploy_multi_app_single_charm_bundle \
	run_deploy_charm_zone_placement_directive \
	run_deploy_charm_unsupported_series \
	run_deploy_local_predeployed_charm \
	run_deploy_default_series \
	run_deploy_not_default_series \
	run_deploy_revision_refresh

run_suite firewall test_bundle_with_exposed_endpoints \
	run_bundle_with_exposed_endpoints

run_suite model test_model_metrics \
	run_empty_model_metrics \
	run_model_metrics_disabled

run_suite refresh test_basic,test_switch \
	run_refresh_local \
	run_refresh_channel \
	run_refresh_channel_no_new_revision \
	run_refresh_revision \
	run_refresh_switch_local_to_ch_channel

run_suite resources test_empty_resources \
	run_empty_resource_fileobjectstore

run_suite secrets_k8s test_add_multiple_secrets_parallel \
	run_test_add_multiple_secrets_parallel
