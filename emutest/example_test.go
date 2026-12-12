package emutest_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"path"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	dns "google.golang.org/api/dns/v1"

	"groundfog.dev/emutest"
)

// New runs an Instance that outlives any one test, as TestMain shares
// across a package's tests, and Close stops it and removes its temporary
// data dir.
func ExampleNew() {
	ctx := context.Background()
	inst, err := emutest.New(ctx, []string{"gcs"})
	if err != nil {
		log.Fatal(err)
	}
	// In TestMain, m.Run() runs the package's tests here.
	fmt.Println(inst.EnvVars()["STORAGE_EMULATOR_HOST"] != "")
	if err := inst.Close(ctx); err != nil {
		log.Fatal(err)
	}
	// Output: true
}

// PubSub connects a Pub/Sub client to the Instance, closed when the test
// ends.
func ExampleInstance_PubSub() {
	asTest(func(t testing.TB) {
		inst := emutest.Start(t, []string{"pubsub"})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c := inst.PubSub(t, "example-proj")
		topic := "projects/example-proj/topics/greetings"
		sub := "projects/example-proj/subscriptions/greetings-sub"
		if _, err := c.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{Name: topic}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.SubscriptionAdminClient.CreateSubscription(ctx, &pubsubpb.Subscription{Name: sub, Topic: topic}); err != nil {
			t.Fatal(err)
		}
		p := c.Publisher(topic)
		defer p.Stop()
		if _, err := p.Publish(ctx, &pubsub.Message{Data: []byte("hello, subscriber")}).Get(ctx); err != nil {
			t.Fatal(err)
		}
		rctx, stop := context.WithCancel(ctx)
		err := c.Subscriber(sub).Receive(rctx, func(_ context.Context, m *pubsub.Message) {
			fmt.Println(string(m.Data))
			m.Ack()
			stop()
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	// Output: hello, subscriber
}

// HTTPOptions connects the REST client library of an API, here Cloud DNS,
// to the Instance.
func ExampleInstance_HTTPOptions() {
	asTest(func(t testing.TB) {
		inst := emutest.Start(t, []string{"dns"})
		opts, err := inst.HTTPOptions("dns")
		if err != nil {
			t.Fatal(err)
		}
		svc, err := dns.NewService(context.Background(), opts...)
		if err != nil {
			t.Fatal(err)
		}
		z, err := svc.ManagedZones.Create("example-proj", &dns.ManagedZone{
			Name: "example-zone", DnsName: "example.test.", Description: "an example",
		}).Do()
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(z.DnsName)
	})
	// Output: example.test.
}

// Start runs an Instance for one test, and Storage connects a Cloud Storage
// client to it. In a test file, the function body is a TestXxx function's.
func ExampleStart() {
	asTest(func(t testing.TB) {
		inst := emutest.Start(t, []string{"gcs"})
		ctx := context.Background()
		b := inst.Storage(t).Bucket("example-bucket")
		if err := b.Create(ctx, "example-proj", nil); err != nil {
			t.Fatal(err)
		}
		w := b.Object("hello.txt").NewWriter(ctx)
		fmt.Fprint(w, "hello, emulator")
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		r, err := b.Object("hello.txt").NewReader(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		got, _ := io.ReadAll(r)
		fmt.Println(string(got))
	})
	// Output: hello, emulator
}

// GRPCOptions connects any gRPC client library to the Instance. An
// Instance from New lives until Close, so TestMain can share one.
func ExampleInstance_GRPCOptions() {
	ctx := context.Background()
	inst, err := emutest.New(ctx, []string{"secrets"})
	if err != nil {
		log.Fatal(err)
	}
	defer inst.Close(ctx)

	sm, err := secretmanager.NewClient(ctx, inst.GRPCOptions()...)
	if err != nil {
		log.Fatal(err)
	}
	defer sm.Close()
	s, err := sm.CreateSecret(ctx, &secretmanagerpb.CreateSecretRequest{
		Parent:   "projects/example-proj",
		SecretId: "api-key",
		Secret:   &secretmanagerpb.Secret{Replication: &secretmanagerpb.Replication{Replication: &secretmanagerpb.Replication_Automatic_{Automatic: &secretmanagerpb.Replication_Automatic{}}}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(path.Base(s.Name))
	// Output: api-key
}

// asTest runs f as `go test` runs a test function, for examples, which get
// no testing.TB: f's cleanups run when it returns, and failing exits.
func asTest(f func(t testing.TB)) {
	t := &exampleTB{}
	defer func() {
		for i := len(t.cleanups) - 1; i >= 0; i-- {
			t.cleanups[i]()
		}
	}()
	f(t)
}

// exampleTB is the part of testing.TB that examples use.
type exampleTB struct {
	testing.TB // nil: calling any other method panics
	cleanups   []func()
}

func (t *exampleTB) Helper()                   {}
func (t *exampleTB) Cleanup(f func())          { t.cleanups = append(t.cleanups, f) }
func (t *exampleTB) Fatal(args ...any)         { log.Fatal(args...) }
func (t *exampleTB) Fatalf(f string, a ...any) { log.Fatalf(f, a...) }
