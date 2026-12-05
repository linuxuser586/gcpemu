// Package ar emulates Artifact Registry (SRS 5.3): the artifactregistry v1
// control plane over gRPC and REST on the gateway, and an OCI Distribution
// v1.1 registry on its own port (default 4561).
//
// # Control plane
//
// Repositories (FR-AR-001) of format DOCKER can be created, read, listed,
// patched and deleted in every Artifact Registry location; create and
// delete return google.longrunning operations (internal/lro). Besides
// STANDARD_REPOSITORY, the REMOTE_REPOSITORY (Docker Hub or a custom
// registry, pulled through a cache) and VIRTUAL_REPOSITORY (members by
// upstream policy priority) modes are served (FR-AR-006, remote.go).
// Other formats return UNIMPLEMENTED. Packages,
// versions, tags and dockerImages (FR-AR-004) are views derived from the
// registry contents. REST is served by transcoding the google.api.http
// annotations of the generated descriptors onto the same gRPC
// implementation, so both surfaces behave identically.
//
// # Registry image names
//
// The registry accepts three spellings of an image name, so that docker,
// crane, ko and containerd work with nothing but a host change:
//
//   - Host mode: the request Host is "LOCATION-docker.pkg.dev" and the path
//     is /v2/PROJECT/REPO/IMAGE[/...]. The location comes from the host.
//   - Location in the path: /v2/LOCATION-docker.pkg.dev/PROJECT/REPO/IMAGE,
//     e.g. "localhost:4561/us-docker.pkg.dev/p/r/app". This keeps the real
//     image reference intact after a registry-host prefix and is
//     unambiguous.
//   - Plain port: /v2/PROJECT/REPO/IMAGE, e.g. "localhost:4561/p/r/app". The
//     repository is found by project and repository ID across locations; if
//     the same ID exists in several locations the request fails with
//     NAME_INVALID naming them, and the caller must use one of the forms
//     above.
//
// In every form the OCI repository name used for blob links, uploads,
// mounts and tags is PROJECT/REPO/IMAGE within the resolved repository, and
// the AR API reports image URIs as LOCATION-docker.pkg.dev/PROJECT/REPO/IMAGE.
//
// # Public registry mirror (FR-GKE-006)
//
// The registry also mirrors public registries for GKE nodes: containerd
// mirror requests (?ns=docker.io) and the path form
// REGISTRY/docker.io/library/busybox are pulled through a persistent,
// digest-verified cache that keeps working offline (mirror.go,
// pullthrough.go, upstream.go). RegistriesYAML renders the k3s node
// configuration (registries.go).
//
// # Registry cleanup (FR-AR-007, ADR 0070)
//
// Deleting a version also drops the blob links of its image that no
// remaining manifest uses, and blob files go once nothing in the registry
// refers to them. A periodic pass (cleanup.go) frees links that no
// manifest uses after a grace period on the Emulator clock, and abandoned
// uploads; in a Deterministic Instance it runs only on `gcpemu time
// advance`.
//
// # Registry auth (FR-AR-003)
//
// Clients are challenged with "WWW-Authenticate: Bearer realm=<host>/v2/token"
// like the real service. The token endpoint and every registry request
// accept Basic credentials "oauth2accesstoken:<emulator access token>" (also
// the "_token", "_dcgcloud_token" and "_dcgcr_<version>_token" user names)
// and "_json_key:<service account key JSON>" (verified against the iam
// service's public keys), and Bearer emulator tokens. Anonymous access is
// allowed when IAM is off or in audit mode; in enforce mode credentials are
// required and artifactregistry.repositories.downloadArtifacts /
// uploadArtifacts / deleteArtifacts are checked on the repository. The --ar-bind listeners
// (lan.go) serve TLS and always require credentials.
package ar

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/artifactregistry/apiv1/artifactregistrypb"
	"google.golang.org/genproto/googleapis/cloud/location"

	"github.com/linuxuser586/gcpemu/internal/emu"
	"github.com/linuxuser586/gcpemu/internal/frontend"
	"github.com/linuxuser586/gcpemu/internal/httpserver"
	"github.com/linuxuser586/gcpemu/internal/inflight"
	"github.com/linuxuser586/gcpemu/internal/lro"
	"github.com/linuxuser586/gcpemu/internal/store"
)

// Service is the Artifact Registry service module.
type Service struct {
	env   *emu.Env
	ops   *lro.Manager
	blobs *blobStore
	api   *api

	mu      sync.Mutex
	srv     *httpserver.Server
	wsrv    *httpserver.Server   // the workload Service endpoint (workload.go)
	lan     []*httpserver.Server // --ar-bind listeners (lan.go)
	lanH    http.Handler         // what they serve, also behind --gfe-bind
	conns   connTracker
	ready   bool
	uploads map[string]*upload

	// Pull-through cache (pullthrough.go): upstream client, base URL
	// overrides, tag TTL, coalesced manifest fetches, in-flight blob
	// downloads and the context they run under.
	upstream     *upstreamClient
	upstreamURLs map[string]string
	tagTTL       time.Duration
	flights      flightGroup
	fetches      map[string]*blobFetch
	bgCtx        context.Context
	bgCancel     context.CancelFunc
	fetchRuns    inflight.Tracker // running upstream fetches, waited for by Reset
	resetting    bool             // no upstream fetch starts while set
	hooks        fetchHooks       // set only by tests; see fetchHooks

	// Registry cleanup (cleanup.go): passMu runs one pass at a time;
	// cleanupLoops runs the periodic pass outside a Deterministic Instance.
	passMu       sync.Mutex
	passStopped  bool // under passMu: Stop ran, so ClockAdvanced runs no pass
	cleanupLoops inflight.Loops
	// dryRunReported holds the version names a dry run has reported in
	// this process (under passMu): each is logged once.
	dryRunReported map[string]bool
}

// New returns the service.
func New(env *emu.Env) emu.Service {
	s := &Service{
		env: env, ops: lro.NewManager(env, "ar"), uploads: map[string]*upload{},
		upstreamURLs: map[string]string{}, tagTTL: defaultTagTTL, fetches: map[string]*blobFetch{},
		dryRunReported: map[string]bool{},
	}
	s.upstream = newUpstreamClient(env.Clock.Now)
	s.bgCtx, s.bgCancel = context.WithCancel(context.Background())
	s.api = &api{s: s}
	return s
}

func (s *Service) Name() string { return "ar" }

// Register installs the artifactregistry gRPC and REST surfaces, the
// Locations mixin and google.longrunning Operations on the gateway.
func (s *Service) Register(r emu.Router) error {
	dir, err := s.env.ServiceDir("ar")
	if err != nil {
		return err
	}
	if s.blobs, err = newBlobStore(dir); err != nil {
		return err
	}
	s.ops.Register(r)
	g := r.GRPC()
	artifactregistrypb.RegisterArtifactRegistryServer(g, s.api)
	if _, taken := g.GetServiceInfo()["google.cloud.location.Locations"]; !taken {
		location.RegisterLocationsServer(g, &locationsServer{s: s})
	}
	r.Mount("artifactregistry", []string{apiHost}, s.restHandler())
	return nil
}

// Start opens the registry listener (FR-AR-002).
func (s *Service) Start(ctx context.Context) error {
	l, err := s.env.Listen("ar")
	if err != nil {
		return err
	}
	// Only containers reach the workload Service endpoint, so a Containerized
	// Instance keeps its --port-range for Published ports (ADR 0012).
	wport := s.env.Config.Port(frontend.RegistryWorkloadEndpoint)
	wl, err := s.env.ListenBind(wport, wport != 0 || !s.env.KeepsPortRange(ctx))
	if err != nil {
		l.Close()
		return fmt.Errorf("Artifact Registry workload Service endpoint: %w", err)
	}
	s.env.Endpoints.Set(frontend.RegistryWorkloadEndpoint, wl.Addr().String())
	h := s.env.Middleware("ar", http.HandlerFunc(s.serveRegistry))
	srv := httpserver.New("Artifact Registry", s.withRegistryAuth(h), s.env.Log)
	srv.ConnState = s.conns.track
	wsrv := httpserver.New("Artifact Registry workload listener", s.workloadHandler(h), s.env.Log)
	wsrv.ConnState = s.conns.track
	lanH := s.lanHandler(h)
	lan := s.startLAN(ctx, l.Addr().(*net.TCPAddr).Port, lanH)
	s.mu.Lock()
	if s.bgCtx.Err() != nil {
		s.bgCtx, s.bgCancel = context.WithCancel(context.Background())
	}
	s.srv, s.wsrv, s.lan, s.lanH, s.ready = srv, wsrv, lan, lanH, true
	s.mu.Unlock()
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.env.Log.Error("ar registry stopped", "err", err)
		}
	}()
	go func() {
		if err := wsrv.Serve(wl); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.env.Log.Error("ar registry workload listener stopped", "err", err)
		}
	}()
	s.passMu.Lock()
	s.passStopped = false
	s.passMu.Unlock()
	if !s.env.Config.Deterministic {
		s.cleanupLoops.Start(s.cleanupLoop)
	}
	return nil
}

// Stop shuts the registry down and stops pending operations and the
// Registry cleanup pass, waiting for a pass in progress.
func (s *Service) Stop(ctx context.Context) error {
	s.ops.Close()
	_ = s.cleanupLoops.Stop(ctx)
	s.passMu.Lock() // waits for a ClockAdvanced pass
	s.passStopped = true
	s.passMu.Unlock()
	s.mu.Lock()
	srv, wsrv, lan := s.srv, s.wsrv, s.lan
	s.srv, s.wsrv, s.lan, s.lanH, s.ready = nil, nil, nil, nil, false
	s.bgCancel()
	s.mu.Unlock()
	for _, l := range lan {
		_ = l.Close()
	}
	if lan != nil {
		s.env.Endpoints.Delete("ar-lan")
	}
	if srv == nil {
		return nil
	}
	// Connections that never sent a request (clients racing http and https
	// pings) would otherwise hold Shutdown for five seconds.
	s.conns.closeNew()
	var werr error
	if wsrv != nil {
		werr = wsrv.Shutdown(ctx)
	}
	return errors.Join(srv.Shutdown(ctx), werr)
}

// connTracker remembers connections that have not yet sent a request.
type connTracker struct {
	mu  sync.Mutex
	new map[net.Conn]struct{}
}

func (c *connTracker) track(conn net.Conn, st http.ConnState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.new == nil {
		c.new = map[net.Conn]struct{}{}
	}
	if st == http.StateNew {
		c.new[conn] = struct{}{}
	} else {
		delete(c.new, conn)
	}
}

func (c *connTracker) closeNew() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for conn := range c.new {
		_ = conn.Close()
		delete(c.new, conn)
	}
}

// Ready reports whether the registry is listening.
func (s *Service) Ready() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ready {
		return errors.New("registry not started")
	}
	return nil
}

// Operations implements emu.OperationLister.
func (s *Service) Operations() []emu.OperationInfo { return s.ops.Operations() }

// ResourceCounts implements emu.ResourceCounter.
func (s *Service) ResourceCounts() map[string]int {
	return store.Counts(s.env.Store, map[string]string{"repositories": nsRepos, "dockerImages": nsManifests, "tags": nsTags})
}

// Snapshot implements emu.Snapshotter: blobs are content-addressed and
// never modified, so they are linked into dir. Uploads in progress are
// not kept, as Reset does not keep them.
func (s *Service) Snapshot(ctx context.Context, dir string) error {
	if s.blobs == nil {
		return nil
	}
	s.blobs.gc.RLock()
	defer s.blobs.gc.RUnlock()
	return emu.LinkTree(filepath.Join(s.blobs.dir, "blobs"), filepath.Join(dir, "blobs"))
}

// Restore implements emu.Snapshotter, after Reset emptied the blob store.
func (s *Service) Restore(ctx context.Context, dir string) error {
	if s.blobs == nil {
		return nil
	}
	s.blobs.gc.Lock()
	defer s.blobs.gc.Unlock()
	return emu.LinkTree(filepath.Join(dir, "blobs"), filepath.Join(s.blobs.dir, "blobs"))
}

var _ emu.StoreCacher = (*Service)(nil)

// IsStoreCache implements emu.StoreCacher: the containerd mirror's
// pull-through cache, written whenever a node pulls an image, is cache.
// Remote repositories cache too, but their images are packages users see.
func (s *Service) IsStoreCache(ns, key string) bool {
	switch ns {
	case nsManifests, nsTags, nsLinks:
	case nsRefs:
		key = refItem(key)
	default:
		return false
	}
	return strings.HasPrefix(key, mirrorProject+"/")
}

// Reset drops pending operations, waiting for running ones (#301), stops
// upstream fetches (blob downloads and manifests) and waits for them, so
// none writes to the blob store while it is emptied (#397) or caches
// anything afterwards (#306), and removes every blob and upload; the
// store is reset by the Instance. Fetches after Reset run on a fresh
// background context. The Registry cleanup pass is stopped, and a pass in
// progress waited for, until ResetDone.
func (s *Service) Reset(ctx context.Context) error {
	if err := s.cleanupLoops.Reset(ctx); err != nil {
		return fmt.Errorf("ar: waiting for the cleanup pass: %w", err)
	}
	s.passMu.Lock()
	defer s.passMu.Unlock()
	s.dryRunReported = map[string]bool{}
	err := s.ops.Reset(ctx)
	s.mu.Lock()
	s.uploads = map[string]*upload{}
	s.resetting = true
	s.bgCancel()
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.resetting = false
		if s.ready {
			s.bgCtx, s.bgCancel = context.WithCancel(context.Background())
		}
		s.mu.Unlock()
	}()
	if werr := s.fetchRuns.Wait(ctx); werr != nil {
		return errors.Join(err, fmt.Errorf("ar: waiting for upstream fetches: %w", werr))
	}
	if s.blobs == nil {
		return err
	}
	s.blobs.gc.Lock()
	defer s.blobs.gc.Unlock()
	return errors.Join(err, s.blobs.reset())
}

// ResetDone implements emu.ResetFinisher: the periodic cleanup pass runs
// again once the store is reset too.
func (s *Service) ResetDone() { s.cleanupLoops.Resume() }

// ClockAdvanced implements emu.ClockObserver: it runs a Registry cleanup
// pass and returns once it has finished (ADR 0070).
func (s *Service) ClockAdvanced(ctx context.Context) error { return s.cleanupPass(ctx) }

// EnvVars implements emu.EnvVarer (FR-CORE-004).
func (s *Service) EnvVars(gw string, endpoints map[string]string) map[string]string {
	out := map[string]string{
		"CLOUDSDK_API_ENDPOINT_OVERRIDES_ARTIFACTREGISTRY": "http://" + gw + "/artifactregistry/",
	}
	if reg := endpoints["ar"]; reg != "" {
		out["GCPEMU_REGISTRY"] = reg
	}
	return out
}

// RegistryAddr returns the registry listener address (host:port), for
// peers such as GKE that configure image pulls (FR-AR-005).
func (s *Service) RegistryAddr() string {
	return s.env.Endpoints.Get("ar")
}

// collect deletes blob files that are no longer referenced by any link or
// manifest.
func (s *Service) collect(digests []string) {
	if len(digests) == 0 {
		return
	}
	s.blobs.gc.Lock()
	defer s.blobs.gc.Unlock()
	_ = s.env.Store.View(func(tx store.Tx) error {
		for _, d := range digests {
			if !store.HasPrefix(tx, nsRefs, d+"|") {
				s.blobs.remove(d)
			}
		}
		return nil
	})
}
