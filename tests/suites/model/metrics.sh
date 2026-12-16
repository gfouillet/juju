# Read the same model-scoped HTTP trace as debug-log, inside the fake
# controller network namespace. The reported machine IP is guest-local.
wait_for_fake_model_metrics() {
	local model=$1 expected=$2 uuid container
	uuid=$(juju show-model "${model}" --format=json | yq -er '.[] | ."model-uuid"')
	container=$(fake_controller_container)
	local deadline=$((SECONDS + 100))
	while (( SECONDS < deadline )); do
		if podman exec "${container}" cat /var/log/juju/logsink.log |
			python3 "${CURRENT_DIR}/tools/fake-provider/check-metrics.py" "${uuid}" "${expected}"; then
			return 0
		fi
		sleep 1
	done
	echo "Timed out waiting for model ${model} to send the expected Charmhub request (${expected})" >&2
	return 1
}

run_model_metrics() {
	# Echo out to ensure nice output to the test suite.
	echo

	testname="model-metrics"

	# The following ensures that a bootstrap juju exists.
	file="${TEST_DIR}/test-${testname}.log"
	ensure "${testname}" "${file}"

	# Deploy ubuntu with a different name, check that the metric send the charm name, not the application name.
	ubuntu_base="ubuntu@20.04"
	juju deploy ubuntu app-one --base "$ubuntu_base"
	juju deploy juju-qa-test --base "$ubuntu_base"
	juju deploy juju-qa-dummy-subordinate --base "$ubuntu_base"
	juju config dummy-subordinate token=becomegreen
	juju relate dummy-subordinate app-one

	wait_for "juju-qa-test" "$(idle_condition "juju-qa-test")"
	wait_for "app-one" "$(idle_condition "app-one")"
	wait_for "dummy-subordinate" "$(idle_subordinate_condition "dummy-subordinate" "app-one" 0)"

	juju relate dummy-subordinate:juju-info juju-qa-test:juju-info
	wait_for "dummy-subordinate" "$(idle_subordinate_condition "dummy-subordinate" "juju-qa-test" 1)"

	juju model-config -m "$testname" logging-config="<root>=INFO;#charmhub=TRACE"

	# Restarting the controller service causes the charmrevisioner worker to run.
	juju ssh -m controller 0 -- sudo systemctl restart jujud-machine-0.service

	# Poll for up to 45s more than it takes the charmrevisioner to run
	# after the controller agent restarts.
	max_attempts=19

	attempt=0
	while true; do
		OUT=$(juju debug-log -m "$testname" --include-module juju.worker.charmrevisioner.client | grep metrics || true)
		if echo "${OUT}" | grep -e '"metrics":{"relations":"juju-qa-test,ubuntu","units":"2"}' -e '"metrics":{"relations":"dummy-subordinate","units":"1"}' -e '"model":{"applications":"3",' -e '"machines":"2",'; then
			green "found expected metrics in debug log"
			break
		fi
		echo "${OUT}"
		attempt=$((attempt + 1))
		if [ $attempt -eq "${max_attempts}" ]; then
			red "timeout: waiting for metrics in debug log $((max_attempts * 5))s"
			exit 5
		fi
		sleep 5
	done

	# clean up
	destroy_model "${testname}"
}

run_empty_model_metrics() {
	# Echo out to ensure nice output to the test suite.
	echo

	testname="empty-model-metrics"

	# The following ensures that a bootstrap juju exists.
	file="${TEST_DIR}/test-${testname}.log"
	ensure "${testname}" "${file}"

	juju add-machine -n 3
	wait_for_machine_agent_status 0 "started"
	wait_for_machine_agent_status 1 "started"
	wait_for_machine_agent_status 2 "started"
	juju model-config -m "$testname" logging-config="<root>=INFO;#charmhub=TRACE"

	if [[ ${BOOTSTRAP_PROVIDER} == fake ]]; then
		wait_for_fake_model_metrics "${testname}" 3
		destroy_model "${testname}"
		return
	fi
	juju ssh -m controller 0 -- sudo systemctl restart jujud-machine-0.service

	# Poll for up to 45s more than it takes the charmrevisioner to run
	# after the controller agent restarts.
	max_attempts=19

	attempt=0
	while true; do
		OUT=$(juju debug-log -m "$testname" --include-module juju.worker.charmrevisioner.client --replay --no-tail | grep metrics || true)
		if echo "${OUT}" | grep '"machines":"3"'; then
			green "found expected empty model metrics in debug log"
			break
		fi
		echo "${OUT}"
		attempt=$((attempt + 1))
		if [ $attempt -eq "${max_attempts}" ]; then
			red "timeout: waiting for empty model metrics in debug log $((max_attempts * 5))s"
			exit 5
		fi
		sleep 5
	done

	# clean up
	destroy_model "${testname}"
}

run_model_metrics_disabled() {
	# Echo out to ensure nice output to the test suite.
	echo

	testname="model-metrics-disabled"

	# The following ensures that a bootstrap juju exists.
	file="${TEST_DIR}/test-${testname}.log"
	ensure "${testname}" "${file}"

	local fixture=ubuntu
	if [[ ${BOOTSTRAP_PROVIDER} == fake ]]; then fixture=ubuntu-lite; fi
	juju deploy "${fixture}" ubuntu -n 2
	wait_for "ubuntu" "$(idle_condition "ubuntu" 0)"
	wait_for "ubuntu" "$(idle_condition "ubuntu" 1)"
	juju model-config disable-telemetry=true
	juju model-config -m "$testname" logging-config="<root>=INFO;#charmhub=TRACE"

	if [[ ${BOOTSTRAP_PROVIDER} == fake ]]; then
		wait_for_fake_model_metrics "${testname}" disabled
		destroy_model "${testname}"
		return
	fi
	juju ssh -m controller 0 -- sudo systemctl restart jujud-machine-0.service

	# Poll for up to 120s more than it takes the charmrevisioner to run
	# after the controller agent restarts.
	max_attempts=34

	attempt=0
	while true; do
		OUT=$(juju debug-log -m "$testname" --include-module juju.worker.charmrevisioner.client --replay --no-tail | grep metrics || true)
		if echo "${OUT}" | grep "metrics" | grep -v '"machines":"2"'; then
			break
		fi
		echo "${OUT}"
		attempt=$((attempt + 1))
		if [ $attempt -eq "${max_attempts}" ]; then
			red "timeout: waiting for no model metrics in debug log $((max_attempts * 5))s"
			exit 5
		fi
		sleep 5
	done

	# clean up
	destroy_model "${testname}"
}

test_model_metrics() {
	if [ -n "$(skip 'test_model_metrics')" ]; then
		echo "==> SKIP: Asked to skip model metrics tests"
		return
	fi

	(
		set_verbosity

		cd .. || exit

		run "run_model_metrics_disabled"
		run "run_empty_model_metrics"
		run "run_model_metrics"
	)

}
