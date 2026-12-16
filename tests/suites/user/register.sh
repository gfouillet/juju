run_user_register() {
	echo

	echo "Check that current user is admin"
	juju whoami --format=json | yq -r '."user"' | check "admin"

	echo "Add user with read rights"
	juju remove-user -y bob 2>/dev/null || true
	local registration token bob_data
	registration=$(juju add-user bob)
	token=$(awk '$1 == "juju" && $2 == "register" { print $3; exit }' <<<"${registration}")
	if [[ -z ${token} ]]; then
		echo "unexpected juju register output"
		return 1
	fi
	juju grant bob read "test-user"

	bob_data=$(mktemp -d "${CREDS_DIR}/register.XXXXXX")
	printf 'secret\nsecret\ntest\nsecret\n' | JUJU_DATA="${bob_data}" juju register "${token}"
	MODELS=$(JUJU_DATA="${bob_data}" juju models)
	check_contains "${MODELS}" "admin/test-user"
}

test_user_register() {
	if [ -n "$(skip 'test_user_register')" ]; then
		echo "==> SKIP: Asked to skip user register tests"
		return
	fi

	(
		set_verbosity

		cd .. || exit

		run "run_user_register"
	)
}
