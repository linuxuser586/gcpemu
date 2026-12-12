// Package emutest starts an in-process groundfog Instance for Go tests
// (FR-CI-009), so that a test can drive Google Cloud client libraries
// against emulators of the Services it names, with no Google Cloud project
// or credentials. Every port is allocated dynamically and state is
// Ephemeral unless WithDataDir says otherwise, so Instances run side by
// side without clashing.
//
// # Starting an Instance
//
// Start runs an Instance for one test and stops it when the test ends:
//
//	inst := emutest.Start(t, []string{"gcs", "pubsub"})
//
// The Instance runs the Services named by their Service IDs ("gcs",
// "pubsub", "secrets", "dns", "sql", …) plus the Services they depend on.
// Options such as WithSeed, WithIAMMode and WithDeterministic customise it
// before it starts.
//
// To share one Instance across a package's tests, start it in TestMain
// with New, which keeps it running until Close:
//
//	var inst *emutest.Instance
//
//	func TestMain(m *testing.M) {
//		ctx := context.Background()
//		var err error
//		if inst, err = emutest.New(ctx, []string{"gcs"}); err != nil {
//			log.Fatal(err)
//		}
//		code := m.Run()
//		_ = inst.Close(ctx)
//		os.Exit(code)
//	}
//
// # Getting clients
//
// Storage and PubSub return ready-made Cloud Storage and Pub/Sub clients,
// closed when the test ends. GRPCOptions returns the client options that
// connect any gRPC client library (cloud.google.com/go/...), and
// HTTPOptions those that connect the REST client library
// (google.golang.org/api/...) of an API, by name. For code that finds the
// emulator through the environment, Setenv sets the client environment
// variables (STORAGE_EMULATOR_HOST, PUBSUB_EMULATOR_HOST, …) for the
// duration of a test, and EnvVars returns them.
//
// # Cleaning up
//
// An Instance from Start is stopped by the test's cleanup, and one from New
// by Close. Stopping an Ephemeral Instance removes its containers, networks
// and volumes, then the temporary data dir it ran in; if they cannot be
// removed, the dir stays behind for the next test process to reclaim. A
// test run that is interrupted (^C, go test -timeout, a killed CI job) runs
// no cleanups, so the first Instance of the next test process reclaims
// what the interrupted run's Instances left. An Instance in WithDataDir is
// Persistent and never reclaimed: its networks and volumes stay until
// `groundfog prune`.
//
// Set GROUNDFOG_TEST_LOG=1 to see the emulator's logs, or
// GROUNDFOG_TEST_LOG_DIR to keep each Instance's debug log in a file there.
// RequireRuntime skips a test on a host with no container runtime.
//
// groundfog's documentation is at https://groundfog.dev, and its Go tests
// guide, https://groundfog.dev/guides/jobs/test-pubsub-and-cloud-storage/#options,
// lists every Option.
package emutest
