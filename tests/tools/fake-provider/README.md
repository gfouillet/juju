# A workload-free IAAS provider for integration tests

Feasibility study against Juju 4.0 at `89c127ef7b`. The first target is a real
CLI and controller API with a simulated cloud. A test qualifies when the code
responsible for its assertion still runs. For example, a test of bundle scale
can use simulated units if Juju actually interprets the bundle, creates two
units and assigns each to a machine. A test of a charm reading a resource needs
the charm to read that resource.

## Interactive development

On Linux, `make fake-provider` installs the standard `juju`,
`jujud-controller` (named `jujud` on disk) and `juju-metadata`. It
packages that controller in the sibling `fake-provider/` directory.
The first preparation downloads the official `juju-controller` charm for the
client's major/minor stable track and architecture. Later preparations reuse
that archive. To refresh it, remove the corresponding
`juju-controller-<track>-stable-<arch>.charm` file and rerun the target.
The client omits the built-in fake cloud from `juju clouds --client --all`
and interactive bootstrap choices. Use `juju show-cloud fake --client` to
look it up by name. Podman is first used during `juju bootstrap fake`.

With the checkout's client on PATH (including through direnv), use the
same shell and client store throughout.

```sh
juju bootstrap fake fake-dev
juju add-model demo
juju deploy ubuntu-lite
juju status --watch 1s
# Press Ctrl-C to leave the status display.
juju destroy-model demo --destroy-storage
juju destroy-controller fake-dev
```

Bootstrap selects the new controller unless `--no-switch` is requested.
The fake provider mounts the prepared charm read-only. Juju imports it
through its local-controller-charm path, so the controller model reports
the charm with local origin and revision 0. An explicit
`--controller-charm-path` takes precedence. Selecting another channel or
Charmhub URL, or using an older tools directory without the charm, uses
the controller's normal Charmhub resolution.
The client registers the controller in the active Juju store.
Bootstrap waits for an authenticated login to advertise the container address
reported for machine 0. The provisioner can then use that endpoint for agent
downloads even if a client requests a machine immediately. Each controller has
its own UUID-labelled Podman container and loopback endpoint. The container
runs independently of the terminal. Normal controller destruction reclaims its
models and removes the container and client registration. Its runtime data
lives on tmpfs.

## Executable prototype

Run from `tests/` on Linux. The runner needs rootless Podman with
`slirp4netns`, a static BusyBox with the `ip` applet, a writable
`/dev/shm`, yq, a Juju client on PATH and network access to Charmhub.
Provide a local Ubuntu 24.04 image, for example with
`podman pull public.ecr.aws/ubuntu/ubuntu:24.04`. Set `JUJU_FAKE_IMAGE`
to use an already cached equivalent. The launcher publishes a loopback-only
TLS port. It creates one disposable container per controller. The real
machine agent needs writable system paths for its own setup inside that
container. Dqlite, the object store, credentials and logs live on tmpfs.

```sh
./main.sh -p fake deploy run_deploy_charm
./main.sh -p fake cli test_model_constraints
```

The runner takes the controller and metadata tool from the same directory
as the client on PATH. It reuses the sibling `fake-provider/` directory
if its controller binary matches. Otherwise it prepares a temporary directory
once per invocation, shared by all three suites of `run-controller-tests.sh`.
To use another prepared directory, set
`JUJU_FAKE_TOOLS_DIR` to the output of `package-controller.sh`.

```sh
export JUJU_FAKE_TOOLS_DIR="$PWD/../.bin/fake-provider"
./tools/fake-provider/run-controller-tests.sh fake
```

Run the additional 36 CI subtests with the checkout's client on PATH:

```sh
tests/tools/fake-provider/run-extended-tests.sh
```

The runner groups cases by suite and checks each named success marker. The
subordinate bundle, recursive subordinate and six CMR integrity cases retain
their LXD coverage. The parallel secrets scenario also retains its Kubernetes
backend run.

### Bootstrap, deployment and removal

1. The suite runs `juju bootstrap fake` with a private client store. The
   provider writes the bootstrap inputs and starts the packaged controller
   inside Podman. The same executable runs `bootstrap-state` and then
   `machine --machine-id 0`.
2. Bootstrap reads the fake cloud type from the controller configuration
   and seeds the database and in-memory bootstrap instance. The controller
   machine reads its provider type and model UUID from its agent config
   and disables its local unit deployer. The API, authenticators, domain
   services, provisioner and model removal workers run normally.
3. For each provisioned workload instance, dummy starts an in-process
   machine session using the provisioner's machine password and nonce.
   The simulator watches the deployer facade for assigned units, provisions
   their passwords, and authenticates a distinct unit session. For
   supported local and Charmhub fixtures, it waits for the uniter API to return the verified
   archive hash, acknowledges each new assigned revision, participates in the
   application's leadership election through the real unit tracker, and reports
   `active` / `idle`. Other charms receive a blocked workload status.
   There is no guest, hook execution, SSH service or action executor.
   See `cmd/jujud-controller/agent/agents_fakeprovider.go`.
4. The integration script calls `juju destroy-model`. Agents acknowledge
   removal over their own facades. The controller's normal workers remove
   cloud instances and the model. The suite also destroys its setup model,
   then runs `juju destroy-controller` to remove the Podman container and its
   private data. A configuration-requested restart rebuilds the controller's
   worker engine in the same process, preserving dummy's live instances.
   Process recovery after a crash and HA remain outside its scope.

## Local timing

### Thirty validated integration subtests on fake and LXD

On 2026-12-16 all 30 cases passed three times on each provider on the same
Linux amd64 host. Each pair ran fake first, then LXD, with no overlapping
benchmark runs. Timing started at the first suite invocation and ended after
the last controller cleanup. Build and packaging preceded the measurements.

| Complete run | Fake (s) | LXD (s) |
| --- | ---: | ---: |
| 1 | 239.36 | 1286.76 |
| 2 | 244.47 | 1177.06 |
| 3 | 228.11 | 1386.23 |
| **Median** | **239.36** | **1286.76** |

The difference between medians was 1047.39 s (81.4%).
LXD took 5.38 times as long as fake for the full selection.

| Suite | Subtests | Median fake (s) | Median LXD (s) |
| --- | ---: | ---: | ---: |
| `authorized_keys` | 1 | 11.14 | 54.92 |
| `charmhub` | 2 | 10.96 | 54.92 |
| `cli` | 7 | 26.69 | 120.21 |
| `deploy` | 3 | 41.19 | 160.49 |
| `machine` | 6 | 68.28 | 468.85 |
| `model` | 4 | 40.91 | 171.54 |
| `user` | 7 | 31.69 | 84.22 |

The runner used eight fresh controllers per pass. The CLI cloud-registration
case ran separately because it leaves a second cloud registered. The other
six CLI cases shared one controller. The harness checked the 30 named success
markers and the exit status of every suite. The selection is recorded in the
[eligibility audit](eligibilite-integration.md).

All runs used the same 4.0.18 client (SHA-256 prefix `74c155f5974b`) and
packaged controller (`33e2f9535b98`). The binary extracted from the LXD
agent archive and the binary installed in one LXD controller from each pass
matched the one mounted by fake. LXD used local agent metadata and
`--model-default enable-os-upgrade=false`. Both providers kept their existing
image caches. Guest initialization and external downloads during a test
contribute to its elapsed time.

### Fake bootstrap with a prepared controller charm

On 2026-12-15 three paired runs exercised the 5 CLI, 3 model and 7 user
subtests on Linux amd64. Both builds used Juju 4.0.18 with the same Go
compiler and build flags. Each suite bootstrapped and destroyed its own
controller. The order was before/after, after/before, before/after.
Artifact preparation and the separate debug probes were outside the timers.
One invocation exited with a shell error after its runner was edited while
it was executing. The table uses its successful rerun.

| Elapsed time | Before | With prepared charm and local HTTP dependency |
| --- | ---: | ---: |
| All 15 subtests, run 1 | 64.85 s | 57.07 s |
| All 15 subtests, run 2 | 65.70 s | 52.06 s |
| All 15 subtests, run 3 | 79.22 s | 54.31 s |
| Median of complete runs | 65.70 s | 54.31 s |
| Median of 9 individual bootstraps | 5.92 s | 2.83 s |
| Individual bootstrap range | 5.28–9.94 s | 1.59–3.23 s |
| Individual bootstrap median absolute deviation | 0.48 s | 0.21 s |

The HTTP server waits for bootstrap to seed the agent and controller charm.
In an original debug trace, Charmhub took about 3 s to serve revision 398.
Machine 0 had already tried the closed port and its API caller came up
1.10 s after the HTTP worker. With the prepared official archive and the
local HTTP dependency, the caller came up 22 ms after the HTTP worker. The
machiner started another 52 ms later. The client still waits for a successful
authenticated status with at least one address for machine 0.

Separate probes sampled HTTPS `/health` and the machine's IP in
authenticated `juju status` during bootstrap. The times below are the
first observations in one probe per configuration, measured from the
bootstrap command. Preparing the charm advances API availability. The
HTTP dependency removes the remaining retry delay before the IP appears.

| Probe | First healthy API | First machine 0 IP |
| --- | ---: | ---: |
| Original | 4.65 s | 5.66 s |
| Prepared archive only | 1.78 s | 5.59 s |
| Local HTTP dependency only | 5.17 s | 5.47 s |
| Both changes | 1.79 s | 2.12 s |

A separate run starting without a tools directory fetched the controller
charm once and passed all 15 subtests. The `run_deploy_charm` subtest also
passed with the prepared controller, including unit readiness and teardown.

### Same optimized build on fake and LXD

On 2026-12-15 both providers passed all 15 subtests in each of three runs
on the same Linux amd64 host. Each runner invocation bootstrapped and
destroyed one controller per suite. The elapsed time includes runner setup
and cleanup. The 4.0.18 client and agent archive were prepared before timing
and reused throughout. The client SHA-256 starts with `25ad06a8c16a`.
The installed agent in all nine LXD guests matched the controller mounted
by fake, with SHA-256 starting with `2dda4be4592b`.

| Complete run | Fake (s) | LXD (s) |
| --- | ---: | ---: |
| 1 (fake first) | 52.25 | 311.88 |
| 2 (LXD first) | 53.28 | 380.73 |
| 3 (fake first) | 55.91 | 219.22 |
| **Median** | **53.28** | **311.88** |

Fake saved 258.60 s per median run (82.9%, a 5.85× speedup). The median
time spent in the three bootstrap commands was 7.31 s on fake and
212.84 s on LXD. Fake used its prepared local controller charm. LXD used
its normal Charmhub bootstrap path, the local agent metadata source and
`--model-default enable-os-upgrade=false`.

### Earlier native bootstrap, 15 CLI, model and user subtests

On 2026-12-15, all 15 subtests passed on both providers on the same Linux
amd64 host. Each row measures one complete suite, including a fresh controller
and teardown. The timers started after the build and archive preparation.
The two providers ran sequentially with the same 4.0.18 client
and archive. The installed controller binary in all three LXD guests matched
the packaged binary by SHA-256. LXD used cached images and
`--model-default enable-os-upgrade=false`.

| Suite | Subtests | Fake (s) | LXD (s) |
| --- | ---: | ---: | ---: |
| CLI | 5 | 13.61 | 209.94 |
| Model | 3 | 23.72 | 200.18 |
| User | 7 | 43.70 | 92.84 |
| **Total** | **15** | **81.03** | **502.96** |

This paired run saved 421.93 s (83.9%). An earlier complete fake run took
257.21 s with the same binary before the archive ownership correction.
The times are single runs and include variable bootstrap costs.

The repeat benchmark used the same 4.0.18 client and controller throughout
(SHA-256 prefixes `696ceb56eb5e` and `fcb6d685190a`). The controller archive
was packaged once. Each timed run passed all 15 subtests and destroyed its
three controllers. The pairs ran sequentially in the order fake/LXD,
LXD/fake, fake/LXD, with local images already present. The timer covered
the entire runner process, including its shell setup and cleanup.

| Run | Fake (s) | LXD (s) |
| --- | ---: | ---: |
| 1 | 74.86 | 240.22 |
| 2 | 69.70 | 201.37 |
| 3 | 71.16 | 384.44 |
| **Median** | **71.16** | **240.22** |

The median saving was 169.06 s (70.4%, or a 3.38× speedup). On the third
LXD run, the user suite's controller took 215 s to bootstrap. Its
cloud-init log records APT fetching 39.2 MB in 183 s.

Across the nine timed fake bootstraps, `podman run` took 0.12–0.20 s per
controller and `juju bootstrap fake` took 5.17–15.71 s. After Podman starts
the container, `waitForController` in
`internal/provider/dummy/local_fakeprovider.go` repeatedly authenticates,
requests status and checks for an address on machine 0. The runner
also spends time on teardown. The combined `destroy-model` calls took
11.85–19.43 s per run.

The earlier 257.21 s and 81.03 s runs can be compared using the
Podman start events and the user journal timestamps of the runner's first
post-bootstrap `yq` check in each suite. This check occurs after creation of
the suite's initial model. In an instrumented run it fell 0.65–0.75 s
after bootstrap returned. From container start to that check the slow
run took approximately 67, 73 and 66 s for CLI, model and user. The
fast run took 6, 9 and 17 s. The three setup intervals therefore
account for about 175 s of the 176 s difference. The historical markers
do not distinguish API startup, machine address publication and the initial
model creation.

Three additional bootstrap probes, excluded from the medians, sampled
HTTPS health and authenticated status while the client waited. The first
healthy responses arrived at 12.4, 30.8 and 20.7 s respectively. In all
three cases the first successful status still showed no IP for machine 0.
The bootstrap commands returned at 16.2, 40.5 and 21.3 s. This separates
the delay before the API can serve requests from the subsequent wait for
machine 0 to become ready.

To repeat with already-built artifacts, run from the checkout with a Juju
client store containing working localhost credentials:

```sh
export PATH="$PWD/_build/linux_amd64/bin:$PATH"
export JUJU_FAKE_TOOLS_DIR=$(mktemp -d)
tests/tools/fake-provider/package-controller.sh "$PWD/_build/linux_amd64/bin" "$JUJU_FAKE_TOOLS_DIR"
tests/tools/fake-provider/run-controller-tests.sh fake
BOOTSTRAP_ADDITIONAL_ARGS="--metadata-source $JUJU_FAKE_TOOLS_DIR --model-default enable-os-upgrade=false" \
  tests/tools/fake-provider/run-controller-tests.sh lxd
```

### Controller binary, `run_deploy_charm`

Historical measurements of the earlier fixture-based runner on the same
Linux amd64 host with a fresh controller on every run.
The clock starts at `main.sh` and stops after teardown of both hosted models
and the controller. Both sides used the 4.0.17 CLI and deployed Charmhub's
`ubuntu-lite` revision 4 on Ubuntu 24.04. Fake ran the checkout's
4.0.18 controller. LXD ran the packaged 4.0.17 controller and agents with
bootstrap guest OS upgrades disabled. Local images were already available.

| Execution | Runs | Wall time |
| --- | ---: | ---: |
| Real controller + dummy, prebuilt binaries | 3 | 28.27 s median (31.39, 28.27, 28.19 s) |
| Real controller + dummy, runner builds with warm Go cache | 1 | 40.02 s |
| LXD | 1 | 210.53 s |

The prebuilt median saved 182.26 s (86.6%, 7.45×). LXD spent 62 s in the
bootstrap helper and 137 s in the deployment subtest. These are local
measurements. LXD also booted its workload guest and executed its charm
hooks. Some runs overlapped other local tests or builds. The earlier LXD
run below illustrates how much the wall time can vary.

From `tests/`, reproduce the LXD suite selection with:

```sh
RUN_LIST=test_deploy,test_deploy_charms RUN_SUBTEST=run_deploy_charm \
  BOOTSTRAP_ADDITIONAL_ARGS='--config enable-os-upgrade=false' ./main.sh -p lxd deploy
```

### Earlier API-server fixture measurements

The following three comparisons used the earlier test-binary fixture in
`controller_test.go`. That fixture seeded the API server and advanced
model removal itself. The current runner uses the controller binary described
above. Keep the fixture measurements separate when comparing timings.

#### Single `run_deploy_charm` case

The same Juju 4.0.17 CLI deployed `ubuntu-lite` revision 4 from
`latest/stable` on Ubuntu 24.04. Each invocation included a fresh controller,
suite model, workload model, the existing idle polling and complete cleanup.
The fake model reported 4.0.18 from the checkout. LXD ran the packaged 4.0.17
agent. To reproduce the equivalent suite setup on LXD, run from `tests/`:

```sh
RUN_LIST=test_deploy,test_deploy_charms RUN_SUBTEST=run_deploy_charm \
  BOOTSTRAP_ADDITIONAL_ARGS='--config enable-os-upgrade=false' ./main.sh -p lxd deploy
```

| Provider and build conditions | Runs | Total wall time |
| --- | ---: | ---: |
| LXD | 1 | 770.78 s |
| Fake, precompiled helper | 3 | 47.56 s median (31.45, 47.56, 67.01 s) |
| Fake, automatic build with warm Go cache | 1 | 36.59 s |

The precompiled median saved 723.22 s (93.8%). LXD spent 249 s in bootstrap
and 509 s in the subtest, including workload model creation and removal.
Guest OS upgrades were disabled for bootstrap. The workload guest used its
normal package updates. These local runs included a fresh network download
of the charm. Some fake runs overlapped LXD guest initialization.

Both providers reported machine 0 started and `ubuntu-lite/0` active/idle.
A separate fault-injection run imposed an HTTP timeout on the archive
download alone. The real deploy resolved the revision, the unit remained
allocating, and the runner exited unsuccessfully after the downloader's retries.

#### The 14 additional controller-only cases

The same Juju 4.0.17 client ran four CLI, three model and seven user subtests
on each provider. Elapsed time covers all three suite invocations, including
three fresh controller bootstraps and their teardown. The original constraints
case was verified separately.

| Provider and build conditions | Runs | Total wall time |
| --- | ---: | ---: |
| LXD, packaged 4.0.17 agent, guest OS upgrades disabled | 1 | 744.06 s |
| Fake, automatic build with warm Go cache | 1 | 33.25 s |
| Fake, precompiled helper | 3 | 18.74 s median (17.98–19.77 s) |

The precompiled helper saved 725.32 s (97.5%) for the batch. The LXD bootstrap
helper accounted for 217, 238 and 211 s, or 666 s overall. All measurements
come from the same host. Some local fake runs overlapped LXD guest startup.
Jobs reusing an existing LXD controller will have a different cost profile.

#### Single constraints case

Elapsed wall time for `./main.sh -p <provider> cli test_model_constraints`
on the same Linux amd64 host with the same Juju 4.0.17 client and a fresh
controller on each run. Timing starts at runner invocation and includes cleanup.

| Provider and build conditions | Runs | Elapsed |
| --- | ---: | --- |
| LXD 6.10.3, packaged 4.0.17 agent | 1 | 462.67 s |
| Fake, automatic build on first invocation with the existing Go cache | 1 | 60.99 s |
| Fake, automatic build with warm Go cache | 1 | 8.01 s |
| Fake, precompiled helper | 3 | 1.16 s median (1.11, 1.16, 1.41 s) |

LXD spent 452 s in the bootstrap helper, including guest OS updates. The
runner reported 0 s for the constraints assertion at whole-second resolution
on both providers. This comparison measures a fresh controller lifecycle.
A CI job that reuses its LXD controller amortizes the largest cost.

## Which tests gain from the fake?

The [per-subtest eligibility audit (French)](eligibilite-integration.md)
lists the assertion, substrate requirements and verification status for every
integration suite in the checkout.

`tests/main.sh` registers 43 suites and defaults to LXD. That list includes
static analysis, CAAS and other providers. For a known CI denominator, the
LXD jobs in `.github/workflows/smoke.yml` select one smoke subtest and four
deploy groups. Running the shell selection wrappers with a recording `run`
function, once for each result of `kvm-ok`, selects **17 subtests without KVM
and 19 with KVM**. This excludes commented calls, AWS image-ID cases, the
non-LXD container case and the separate export-overlay test.

| LXD selections (names omit the common `run_` prefix) | What must work for the result to be meaningful |
| --- | --- |
| `deploy_revision_fail`, `deploy_specific_series` | Configured client and model. The latter also needs real Charmhub resolution, deployment and status reporting of the two bases. Neither assertion waits for a unit. |
| `deploy_charm_unsupported_series` | Checks the nonzero exit status and the requested base/channel diagnostic. |
| `deploy_bundle_overlay`, `deploy_multi_app_single_charm_bundle` | Keep bundle application, charm download and unit assignment real. Two simulated units must independently reach idle. A forced download failure must keep the units from appearing ready. |
| `deploy_charm`, `charmhub_deploy` (smoke) | `deploy_charm` passes with the simulated `ubuntu-lite` unit. Its assertion observes an idle agent and a non-error workload status. Keep real deployment smoke coverage for agent startup and hooks. |
| `deploy_local_predeployed_charm`, `deploy_revision_refresh` | Both pass on fake. Local upload and reuse use a downloaded archive. Refresh checks the real assigned revision, channel and unit convergence. |
| `deploy_bundle` | Also needs subordinate units, their attachment to principals and nested status output. |
| `deploy_default_series`, `deploy_not_default_series` | Fake uses the multi-base ubuntu-lite fixture. The real-provider path retains the tmpfs directive. Both check the selected base in status. |
| `deploy_trusted_bundle`, `resolve_charm`, `deploy_revision`, `deploy_revision_resource`, `deploy_cmr_bundle` | Keep on a real substrate initially. These cover credential access in a test charm, a failed install hook, reading specific resource contents, or propagating status across a model relation. The trust script checks CLI rejection and idle, although its charm also attempts credential access. |
| KVM adds `deploy_charm_placement_directive`, `deploy_charm_zone_placement_directive` | The first needs nested machines. The latter could be a separate placement test once the fake advertises a zone, accepts the directive and reports the assigned hardware. Its LXD wrapper also gates it on KVM. |

For the first simulation of principal units, the two no-idle cases and the two
bundle cases are four specific candidates among the 17. The simple deploy and
smoke cases add two orchestration checks with reduced end-to-end coverage.
A majority of this CI matrix would require more than synthetic machine and
unit status alone. Subtest counts also differ from minutes saved when a
remaining LXD case keeps an entire job's bootstrap on the critical path.

### Candidates elsewhere in the integration runner

The broader opportunity starts **before provisioning any workload machine**.
All 15 calls below have passed against the fake controller.

| Suite | Subtests (omit `run_`) | Required behavior |
| --- | --- | --- |
| `cli` (5) | `model_constraints`, `model_config_cloudinit_userdata`, `model_defaults_isomorphic`, `model_defaults_cloudinit_userdata`, `model_defaults_boolean` | Round-trip typed config, cloud defaults, YAML and constraints. The cloud-init test only reads the configured value. |
| `model` (3) | `model_config`, `model_destroy`, `empty_model_status` | Validate/reset a config key, switch between models, remove an empty model, format status. |
| `user` (7) | `user_grant_revoke`, `user_grant_revoke_external`, `user_disable_enable`, `user_controller_access`, `user_remove`, `user_change_password`, `user_register` | Keep Juju's real users, permissions, registration and login. The registration client has its own per-run directory. |

Next candidates are `cli/run_diff_bundle_reflexive` (real bundle diff),
`agents/run_charmhub_charmrevisionupdater` (real revision-update worker),
`model/run_status_filters` (four units, leader selection and machine mapping)
and five of the six `refresh` calls (revision, channel or local upload).
`refresh/run_refresh_local_resources` reads a message produced by the charm.
`authorized_keys/run_user_ssh_keys` exercises the model key registry and two
external key sources. Its sibling `run_machine_ssh` needs a guest.

Several apparently cheap suites depend on workloads: `actions` runs charm
code, `appdata` reads a file via SSH, `relations/run_relation_data_exchange`
uses hook tools, and `resources/basic.sh` checks resource contents through the
workload status message. The two eligible model metrics tests read actual Charmhub requests
from the model log in the fake controller. Leave guest execution, host
networking, persistent disks, HA, migration
and upgrades on their existing substrates. Client-only calls such as
`cli/run_unregister` and `charmhub` find/info can be scheduled without their
suite's controller setup. No fake cloud feature is needed there.

## Proposed provider and controller contract

1. **One owning process per controller.** Bootstrap starts the standard
   controller in Podman on a loopback TLS endpoint and registers its address,
   CA, account and model with the job's isolated Juju client store. Subsequent
   CLI invocations reconnect to that process. Use the existing RPC server,
   facades and domain services. The job owns the process and cleans it up on
   cancellation as well as normal teardown. No per-machine or per-unit process.
2. **Model-scoped cloud state.** Start from `internal/provider/dummy/environs.go`.
   `environs.CloudEnvironProvider.Open` reopens a model by UUID.
   `ModelResources` provisions the hosted model's empty inventory.
   `BootstrapEnviron` creates the controller model and machine 0.
   `InstanceBroker`, `InstanceLister` and `instances.Instance` cover
   start, stop, list, hardware and synthetic addresses. Honor partial/missing
   IDs, repeated stop and isolated destruction. The standard Linux client
   resolves the provider by explicit name. Only a controller bootstrapped on
   `fake` seeds that cloud type in its database.
3. **Keep the state owner explicit.** Dummy's bootstrap finalizer returns
   without starting an API listener. Its package-level map is private to each
   process, and `CreateModelResources` preserves inventory on retries. Keep all
   cloud resources in memory. For controller state, try one named in-memory
   SQLite database per controller/model namespace with the real schema,
   connection lifetime and change notifications. Validate multiple connections
   and namespace isolation. Keep charm blobs in a memory object store. The
   current fixture's temporary filesystem is an explicit prototype limitation.
4. **Agents only where a test needs them.** First serve login, machine 0
   readiness, model creation/removal, config, status and debug-log. Then add
   a test worker in the same process which observes real provisioning,
   downloads and assignments, reports machine presence and acknowledges each
   assigned unit through the agent contracts. Record the unit's real assigned
   machine and revision before publishing `idle`. Track machine agent,
   unit agent and workload status separately. Propagate failed downloads and
   removals. The production paths in `apiserver/facades/agent/uniter/status.go`
   already distinguish those statuses. A fixture workload can publish
   `active` only for an explicitly supported fixture and lifecycle.
5. **Explicit capabilities.** Start with plain IAAS machines and principal
   units. Requests for guest execution, SSH, actions, real storage, nested
   containers or an unknown workload must fail promptly with an operation and
   an unsupported-capability error at the first boundary that knows it. For
   asynchronous requests surface the failure to the runner immediately.
   An unexpected unsupported operation in an admitted test fails the job.

## Runner integration and acceptance

The runner exercises the 15 controller-only assertions using the suite's
normal setup and teardown. A multi-application bundle also needs real download
and assignment errors to propagate through status. Force a download failure
when validating that path.

For the CI decision, record cold bootstrap, test body, cleanup and whole-job
wall time using the same build and Charmhub cache policy. Compare repeated
runs including LXD controller reuse. Report the count of eligible subtests
actually run and passed, remaining LXD jobs and runner minutes saved. Extend
the inventory with the external CI job selection and durations before making
a claim about a majority of all eligible integration tests.
