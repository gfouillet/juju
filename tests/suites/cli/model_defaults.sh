run_model_defaults_isomorphic() {
	echo

	FILE=$(mktemp)

	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --format=yaml | juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --ignore-read-only-fields --file -
}

run_model_defaults_cloudinit_userdata() {
	echo

	FILE=$(mktemp)

	cat <<EOF >"${FILE}"
cloudinit-userdata: |
  packages:
    - shellcheck
EOF

	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --file "${FILE}"
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" cloudinit-userdata --format=yaml | grep -q 'default: ""'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" cloudinit-userdata --format=yaml | grep -q "shellcheck"
}

run_model_defaults_boolean() {
	echo

	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" automatically-retry-hooks --format=json | yq '."automatically-retry-hooks"."default"' | grep '^true$'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" automatically-retry-hooks=false
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" automatically-retry-hooks --format=json | yq '."automatically-retry-hooks"."controller"' | grep '^false$'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" | grep -E 'automatically-retry-hooks +true +false'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" automatically-retry-hooks --format=yaml | grep 'default: true'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" automatically-retry-hooks --format=yaml | grep 'controller: false'
}

run_model_defaults_region_aws() {
	local region=aws/ca-central-1
	if [[ ${BOOTSTRAP_PROVIDER} == fake ]]; then region=${BOOTSTRAPPED_CLOUD_REGION}; fi
	echo

	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --format=json test-mode | yq -e '."test-mode"."default" == false' | check '^true$'
	juju model-defaults --region="${region}" --format=yaml test-mode=true
	juju model-defaults --region="${region}" --format=json test-mode | yq -e '."test-mode".regions[0].value == true' | check '^true$'
	juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --format=json test-mode | REGION="${region#*/}" yq -e '."test-mode".regions[] | select(.name == strenv(REGION)).value == true' | check '^true$'
}

test_model_defaults() {
	if [ "$(skip 'test_model_defaults')" ]; then
		echo "==> TEST SKIPPED: model defaults"
		return
	fi

	(
		set_verbosity

		cd .. || exit

		# save model-defaults
		SAVED_DEFAULTS_FILE=$(mktemp)
		juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --format=yaml >"${SAVED_DEFAULTS_FILE}"

		run "run_model_defaults_isomorphic"
		run "run_model_defaults_cloudinit_userdata"
		run "run_model_defaults_boolean"

		case "${BOOTSTRAP_PROVIDER-}" in
		"ec2" | "fake")
			run "run_model_defaults_region_aws"
			;;
		*)
			echo "==> TEST SKIPPED: run_model_defaults_region_aws runs on AWS only"
			;;
		esac

		# restore model-defaults
		juju model-defaults --cloud "${BOOTSTRAPPED_CLOUD}" --ignore-read-only-fields --file "${SAVED_DEFAULTS_FILE}"
	)
}
