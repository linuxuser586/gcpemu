---
title: Test Pub/Sub and Cloud Storage code
description: Run tests against emulated Pub/Sub and Cloud Storage, from any language with groundfog run, or from Go tests with the emutest package.
sidebar:
  order: 1
---

## Any language: `groundfog run`

The client libraries pick the emulator up from the variables `groundfog env` prints
(`STORAGE_EMULATOR_HOST`, `PUBSUB_EMULATOR_HOST`, …), so a test suite needs no code change. Start
an Instance for the length of one command:

```sh
groundfog run --services gcs,pubsub --seed seed.yaml -- go test ./...
```

or keep one running while you work:

```sh
groundfog start --detach --services gcs,pubsub --seed seed.yaml
eval "$(groundfog env)"
pytest            # or npm test, mvn test, go test ./...
groundfog stop
```

A [Seed file](/guides/running/seed-files/) declares the buckets, topics and subscriptions the tests
expect. [Run one command](/guides/running/run-one-command/) and
[Wait for resources](/guides/running/wait-for-resources/) have the details, and the
[Cloud Storage](/guides/products/cloud-storage/) and [Pub/Sub](/guides/products/pubsub/) pages
list what each emulates.

## Go tests: `emutest`

`groundfog.dev/emutest` runs an in-process Instance with the Services you name
(plus their dependencies), on dynamic ports, Ephemeral by default. `emutest.Start(t, …)` runs one
for a test and stops it at the test's cleanup:

```go
inst := emutest.Start(t, []string{"gcs", "pubsub", "secrets", "dns"})

sc := inst.Storage(t)              // *storage.Client, closed at cleanup
ps := inst.PubSub(t, "my-project") // *pubsub.Client (cloud.google.com/go/pubsub/v2)

// Endpoint overrides for any gRPC client library: the API gateway, no authentication, insecure transport.
sm, err := secretmanager.NewClient(ctx, inst.GRPCOptions()...)

// Endpoint overrides for any REST client library, by API name: "storage", "compute", "dns", "sqladmin", …
opts, err := inst.HTTPOptions("dns") // fails for an API the Instance doesn't serve
svc, err := dns.NewService(ctx, opts...)

inst.Setenv(t) // or the client env vars (STORAGE_EMULATOR_HOST, …) for this test
```

To share one Instance across a package's tests, start it in `TestMain` with `emutest.New` and
stop it with `Close`, which also removes its temporary data dir (unless its containers could not be
removed; the next test process reclaims them then):

```go
var inst *emutest.Instance

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if inst, err = emutest.New(ctx, []string{"gcs"}); err != nil {
		log.Fatal(err)
	}
	code := m.Run()
	_ = inst.Close(ctx)
	os.Exit(code)
}
```

### Options

For `Start` and `New`:

| Option | Effect |
| --- | --- |
| `WithSeed(path)` | Applies a Seed file before the Instance is ready |
| `WithDataDir(dir)` | A Persistent Instance in `dir` instead of an Ephemeral one. Its networks and volumes outlive the test until `groundfog prune` |
| `WithTestDataDir(t, dir)` | A Persistent Instance in a Test data dir, such as `t.TempDir()`. Restarts within the test keep its state, and its containers, networks and volumes are removed when the test ends |
| `WithOperationLatency(serviceID, d)` | The Service's Operations complete after `d` (`--lro-latency`) |
| `WithStrictProjects()` | Refuses undeclared projects (`--strict-projects`) |
| `WithOffline()` | Never reaches the internet (`--offline`) |
| `WithIAMMode(mode)` | `off`, `audit` or `enforce` |
| `WithDeterministic()` | A [Deterministic Instance](/guides/running/deterministic-instances/) |
| `WithConsole()` | Serves the Web console |
| `WithSQLHostClients()` | Cloud SQL host clients on loopback (below) |

### Interrupted runs

A test run that is interrupted (`^C`, `go test -timeout`, a killed CI job) runs no cleanups, so its
Instances' containers, networks and volumes stay behind. The first Instance of the next test
process that starts one reclaims them, along with the Ephemeral and `WithTestDataDir` dirs that
held them. A test holds a lock on a file in its dir until its Instance's resources are removed, so
only the dirs of tests that have ended are reclaimed. `WithDataDir` dirs never are; `groundfog prune`
removes what their Instances leave. A failed reclaim is logged and never fails the test.

### Logs, runtimes and clusters

Set `GROUNDFOG_TEST_LOG=1` to see the emulator's logs, or `GROUNDFOG_TEST_LOG_DIR` to keep each Instance's
debug log in a file there named after its test. `RequireRuntime(t)` skips a test without a
container runtime; GKE tests call `HoldClusterSlot(t)` to limit how many clusters run at once
(`GROUNDFOG_TEST_CLUSTERS`, default 2).

On a VM runtime, Cloud SQL instances started by `emutest` serve no host clients on a loopback
address, so a test reaches each one on its published port (`GROUNDFOG_SQL_<INSTANCE>`).
`emutest.WithSQLHostClients()` serves them as `groundfog` does, for tests that dial the address an
instance reports. On a host without loopback aliases, such a test waits until no other `emutest`
test of the same user is serving on `127.0.0.1`.

An `emutest` Instance does not take the `CI=true` defaults: it logs text and serves the Web console
in CI too ([Configuration](/reference/configuration/)).
