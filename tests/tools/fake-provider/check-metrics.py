"""Check actual Charmhub refresh requests in a model's Juju logsink stream."""
import json
import sys


def matches(record, model_uuid, expected):
    if (record.get("model-uuid") != model_uuid
            or record.get("module") != "juju.worker.charmrevisioner.client"):
        return False
    message = record.get("message", "")
    if not message.startswith("POST request POST /v2/charms/refresh "):
        return False
    for line in message.splitlines():
        if line.startswith("{"):
            request = json.loads(line)
            if expected == "disabled":
                # A real refresh for a deployed charm demonstrates a worker cycle.
                return (bool(request.get("actions")) and "metrics" not in request
                        and all("metrics" not in app for app in request["context"]))
            return request.get("metrics", {}).get("model", {}).get("machines") == expected
    return False


if __name__ == "__main__":
    model, expected = sys.argv[1:]
    # Drain the pipe even on success so pipefail cannot turn SIGPIPE into failure.
    found = False
    for row in sys.stdin:
        if matches(json.loads(row), model, expected):
            found = True
    sys.exit(0 if found else 1)
