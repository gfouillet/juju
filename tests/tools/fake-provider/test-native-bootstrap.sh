#!/usr/bin/env bash
# Exercise independent CLI invocations after the bootstrap process exits.
set -euo pipefail
export JUJU_DATA
JUJU_DATA=$(mktemp -d)
unset JUJU_CONTROLLER JUJU_MODEL
cleanup() {
	if juju controllers --format=json | jq -e '.controllers["fake-dev"]' >/dev/null; then
		juju destroy-controller fake-dev --destroy-all-models --destroy-storage --no-prompt
	fi
	rm -rf -- "$JUJU_DATA"
}
trap cleanup EXIT

juju clouds --client --all --format=json | jq -e 'has("aws") and (has("fake") | not)' >/dev/null
juju show-cloud fake --client --format=json | jq -e '.[0].type == "fake"' >/dev/null
juju bootstrap fake fake-dev
[[ $(juju switch) == fake-dev ]]
if juju bootstrap fake fake-dev; then
	echo 'duplicate controller name accepted' >&2
	exit 1
fi
juju add-model demo
juju status --format=json | jq -e '.model.name == "demo"' >/dev/null
juju destroy-model demo --destroy-storage --no-prompt
juju destroy-controller fake-dev --no-prompt
juju controllers --format=json | jq -e '.controllers["fake-dev"] == null' >/dev/null
