run_metrics() {
	echo

	juju switch controller
	if [[ ${BOOTSTRAP_PROVIDER} == fake ]]; then
		OUT=$(podman exec "$(fake_controller_container)" juju-introspect --agent=machine-0 metrics)
	else
		OUT=$(
			juju ssh 0 <<EOF
. /etc/profile.d/juju-introspection.sh
juju_metrics
EOF
		)
	fi
	check_contains "${OUT}" juju_apiserver_connections

}

test_metrics() {
	if [ -n "$(skip 'test_metrics')" ]; then
		echo "==> SKIP: Asked to skip controller metrics tests"
		return
	fi

	(
		set_verbosity

		cd .. || exit

		run "run_metrics"
	)
}
