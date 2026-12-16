run_controller_credentials() {
	echo

	juju show-cloud --controller "${BOOTSTRAPPED_JUJU_CTRL_NAME}" aws 2>/dev/null || juju add-cloud --controller "${BOOTSTRAPPED_JUJU_CTRL_NAME}" aws --force
	juju add-credential aws -f "./tests/suites/credential/credentials-data/fake-credentials.yaml" --controller "${BOOTSTRAPPED_JUJU_CTRL_NAME}"
	local filter='."controller-credentials".aws."cloud-credentials"."fake-credential-name"'
	local credential
	credential=$(juju credentials aws --controller "${BOOTSTRAPPED_JUJU_CTRL_NAME}" --format=json | yq -e -o=json -I=0 "${filter}")
	yq -e '."auth-type" == "access-key" and (.details | length) == 1 and .details."access-key" == "fake-access-key"' <<<"${credential}" | check '^true$'

	credential=$(juju credentials aws --controller "${BOOTSTRAPPED_JUJU_CTRL_NAME}" --show-secrets --format=json | yq -e -o=json -I=0 "${filter}")
	yq -e '."auth-type" == "access-key" and (.details | length) == 2 and .details."access-key" == "fake-access-key" and .details."secret-key" == "fake-secret-key"' <<<"${credential}" | check '^true$'
}

test_controller_credentials() {
	if [ "$(skip 'test_controller_credentials' 'test_credentials')" ]; then
		echo "==> TEST SKIPPED: credentials"
		return
	fi

	(
		set_verbosity

		cd .. || exit

		file="${TEST_DIR}/test-credential.log"
		bootstrap "test-credential" "${file}"

		run "run_controller_credentials"
		# TODO: remove credential afterwards - even if test fails
		# juju remove-credential aws fake-credential-name || true

		destroy_controller "test-credential"
	)
}
