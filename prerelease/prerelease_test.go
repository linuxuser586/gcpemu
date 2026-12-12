//go:build prerelease

package prerelease

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"groundfog.dev/internal/hosttest"
)

// The variables `just prerelease` exports its runtimes and image
// parameters as.
const (
	runtimesEnv = "GROUNDFOG_PRERELEASE_RUNTIMES"
	imageEnv    = "GROUNDFOG_PRERELEASE_IMAGE"
)

const (
	repo    = ".."
	project = "prerelease"
	region  = "us-central1"
	zone    = region + "-a"
)

// sqlFlags create the checklist's Cloud SQL instances. db-f1-micro is an
// ENTERPRISE tier, and POSTGRES_16 defaults to ENTERPRISE_PLUS. Host
// clients connect from 127.0.0.1, which a connection straight to the
// public IP needs in the authorized networks; the connectors don't.
var sqlFlags = []string{"--database-version=POSTGRES_16", "--edition=ENTERPRISE", "--tier=db-f1-micro", "--region=" + region,
	"--authorized-networks=127.0.0.1/32"}

// required lists the Required runtimes of each OS, by docker context.
var required = map[string][]string{
	"darwin":  {"desktop-linux", "colima"},
	"windows": {"desktop-linux"},
}

func isRequired(rt string) bool { return slices.Contains(required[goruntime.GOOS], rt) }

// runtimes returns the docker contexts to check: those `just prerelease`
// names, or the
// Required runtimes of this OS.
func runtimes() []string {
	if v := os.Getenv(runtimesEnv); v != "" {
		return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' })
	}
	return required[goruntime.GOOS]
}

// TestHostChecks runs the suite of this OS on each runtime in turn.
func TestHostChecks(t *testing.T) {
	rts := runtimes()
	if len(rts) == 0 {
		t.Skipf("no runtime to check on %s: name VM runtimes' docker contexts: just prerelease <context,...>", goruntime.GOOS)
	}
	reclaimEndedTests(t, rts)
	suite := hostInstanceChecks
	if goruntime.GOOS == "windows" {
		suite = containerizedChecks
	}
	for _, rt := range rts {
		t.Run(rt, func(t *testing.T) { suite(t, rt) })
	}
}

// ---- The summary ----

type result struct{ runtime, step, outcome string }

// runSummary is what the report says about a run.
type runSummary struct {
	commit   string
	results  []result
	versions map[string]string
	// notes says why a runtime's setup didn't pass, by runtime.
	notes map[string]string
}

var summary struct {
	sync.Mutex
	runSummary
}

func record(rt, step, outcome string) {
	summary.Lock()
	defer summary.Unlock()
	summary.results = append(summary.results, result{rt, step, outcome})
}

func outcome(t *testing.T) string {
	switch {
	case t.Failed():
		return "fail"
	case t.Skipped():
		return "skip"
	}
	return "pass"
}

// step runs fn as subtest name of runtime rt, with its own deadline, and
// records how it ended. Its output goes to its log as well as the
// terminal. It reports whether it passed or skipped.
func step(t *testing.T, rt, name string, timeout time.Duration, fn func(t *testing.T, ctx context.Context)) bool {
	return t.Run(name, func(t *testing.T) {
		logs.to(stepLog(rt, name))
		// The last cleanup, so the log has the others' output.
		t.Cleanup(logs.end)
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		defer func() { record(rt, name, outcome(t)) }()
		fn(t, ctx)
	})
}

// setup records the setup of runtime rt as its first row: a fail or skip
// when t ends before done is called, a pass once it is. Its output, with
// the note of a setup that doesn't pass, goes to its log until then. The
// output of the cleanups of what setup started, such as RunEmulator's
// dump of the container's logs, goes to rt's teardown log.
func setup(t *testing.T, rt string) (done func()) {
	logs.to(stepLog(rt, "setup"))
	finished := false
	t.Cleanup(func() {
		logs.end()
		if !finished {
			record(rt, "setup", outcome(t))
		}
	})
	return func() {
		logs.end()
		finished = true
		record(rt, "setup", "pass")
		// After the steps, before the cleanups setup registered.
		t.Cleanup(func() { logs.to(stepLog(rt, "teardown")) })
	}
}

// fakeRunEnv names a dir for the report and logs of TestFakeRun, which
// runs only when it is set.
const fakeRunEnv = "GROUNDFOG_PRERELEASE_FAKE_RUN"

func TestMain(m *testing.M) {
	if os.Getenv(fakeGroundfogEnv) != "" {
		os.Exit(fakeGroundfog(os.Args[1:]))
	}
	if d := os.Getenv(fakeRunEnv); d != "" {
		distDir = d
	}
	summary.commit = commit()
	summary.versions = map[string]string{}
	summary.notes = map[string]string{}
	stop := keepSudo()
	var err error
	if logs, err = teeStdout(); err != nil {
		fmt.Fprintf(os.Stderr, "the steps' output is not saved: %v\n", err)
	}
	code := m.Run()
	logs.stop()
	stop()
	if report() && code == 0 {
		code = 1
	}
	os.Exit(code)
}

// commit names the commit under test, with "-dirty" for local changes.
func commit() string {
	out, err := exec.Command("git", "-C", repo, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	c := strings.TrimSpace(string(out))
	if st, _ := exec.Command("git", "-C", repo, "status", "--porcelain").Output(); len(st) > 0 {
		c += "-dirty"
	}
	return c
}

// distDir holds the report, dist/prerelease-<os>-<commit>.md, and the
// steps' logs, dist/prerelease-<os>-<commit>/<runtime>/<step>.log.
var distDir = filepath.Join(repo, "dist")

// name is the report's name without .md, and its logs' dir.
func (s *runSummary) name() string {
	return fmt.Sprintf("prerelease-%s-%s", goruntime.GOOS, s.commit)
}

// logLink is the log of runtime rt's step, relative to distDir and the
// report, with forward slashes.
func (s *runSummary) logLink(rt, step string) string {
	return s.name() + "/" + rt + "/" + step + ".log"
}

// stepLog is the file of runtime rt's step's log.
func stepLog(rt, step string) string {
	return filepath.Join(distDir, filepath.FromSlash(summary.logLink(rt, step)))
}

// report prints the summary and writes it to dist/. It reports whether a
// Required runtime was skipped, which fails the run: a release waits for
// every Required runtime.
func report() (requiredSkipped bool) {
	summary.Lock()
	defer summary.Unlock()
	if len(summary.results) == 0 {
		return false
	}
	md, requiredSkipped := summary.markdown(time.Now())
	fmt.Print("\n" + md)
	path := filepath.Join(distDir, summary.name()+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		if err := os.WriteFile(path, []byte(md), 0o644); err == nil {
			fmt.Printf("\nwritten to %s, with each step's log in %s\n", path, filepath.Join(distDir, summary.name()))
		}
	}
	return requiredSkipped
}

// markdown is the report of the run at now: a table of runtime × step,
// whose fail cells link to the step's log, and the notes, which link to
// setup's. It reports whether a Required runtime was skipped.
func (s *runSummary) markdown(now time.Time) (md string, requiredSkipped bool) {
	var rts, steps []string
	cell := map[[2]string]string{}
	for _, r := range s.results {
		if !slices.Contains(rts, r.runtime) {
			rts = append(rts, r.runtime)
		}
		if !slices.Contains(steps, r.step) {
			steps = append(steps, r.step)
		}
		c := r.outcome
		if c == "fail" {
			c = fmt.Sprintf("[fail](%s)", s.logLink(r.runtime, r.step))
		}
		cell[[2]string{r.runtime, r.step}] = c
		if r.outcome == "skip" && r.step == "setup" && isRequired(r.runtime) {
			requiredSkipped = true
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Pre-release host checks\n\n%s/%s, commit %s, %s\n\n", goruntime.GOOS, goruntime.GOARCH, s.commit, now.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "| Runtime | Version | %s |\n|---|---|%s\n", strings.Join(steps, " | "), strings.Repeat("---|", len(steps)))
	for _, rt := range rts {
		kind := "best-effort"
		if isRequired(rt) {
			kind = "required"
		}
		fmt.Fprintf(&b, "| %s (%s) | %s |", rt, kind, s.versions[rt])
		for _, st := range steps {
			fmt.Fprintf(&b, " %s |", cmp.Or(cell[[2]string{rt, st}], "-"))
		}
		b.WriteByte('\n')
	}
	if len(s.notes) > 0 {
		b.WriteByte('\n')
	}
	for _, rt := range rts {
		if n := s.notes[rt]; n != "" {
			fmt.Fprintf(&b, "- %s: %s ([log](%s))\n", rt, n, s.logLink(rt, "setup"))
		}
	}
	if requiredSkipped {
		b.WriteString("\nA Required runtime was skipped, so the release is not checked.\n")
	}
	return b.String(), requiredSkipped
}

// ---- Runtimes ----

// minMemory is the least memory a runtime's VM may report for the
// Reference stack's cluster and Istio: Colima's and Podman machine's
// default 2 GiB runs out. A VM given 8 GiB reports a little less, its
// kernel's share.
const minMemory = 7 << 30

// memoryHint says how to give runtime rt's VM 8 GiB.
func memoryHint(rt string) string {
	switch tableRow(rt) {
	case "Docker Desktop":
		return "Docker Desktop: Settings > Resources > Memory limit"
	case "Colima":
		return "colima stop && colima start --memory 8"
	case "OrbStack":
		return "orbctl config set memory_mib 8192"
	case "Podman machine":
		return "podman machine stop && podman machine set --memory 8192 && podman machine start"
	}
	return "see the runtime's settings"
}

// useRuntime points docker and groundfog at the docker context rt for the
// rest of t, and records the runtime's version. A Required runtime that
// is missing, not running or short of memory fails t; a Best-effort one
// skips it.
func useRuntime(t *testing.T, rt string) {
	t.Helper()
	missing := func(format string, args ...any) {
		t.Helper()
		reason := fmt.Sprintf(format, args...)
		summary.Lock()
		summary.notes[rt], _, _ = strings.Cut(reason, "\n")
		summary.Unlock()
		if isRequired(rt) {
			t.Fatal(reason)
		}
		t.Skip(reason)
	}
	if out, err := exec.Command("docker", "context", "inspect", rt).CombinedOutput(); err != nil {
		missing("runtime %s: no docker context %q: %v\n%s", rt, rt, err, out)
	}
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("DOCKER_CONTEXT", rt)
	out, err := exec.Command("docker", "info", "--format", "{{.MemTotal}}").CombinedOutput()
	if err != nil {
		missing("runtime %s does not answer: %v\n%s", rt, err, out)
	}
	if mem, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err != nil {
		t.Fatalf("runtime %s: docker info's MemTotal %q: %v", rt, out, err)
	} else if mem < minMemory {
		missing("runtime %s has %.1f GiB of memory; the Reference stack needs its VM given 8 GiB (%s)", rt, float64(mem)/(1<<30), memoryHint(rt))
	}
	v := runtimeVersion(rt)
	summary.Lock()
	summary.versions[rt] = v
	summary.Unlock()
	t.Logf("runtime %s: %s", rt, v)
}

var versionRE = regexp.MustCompile(`\d+\.\d+(\.\d+)?`)

// runtimeVersion is the version of the runtime behind docker context rt
// (Docker Desktop's, Colima's, ...), or its engine's when that is all
// there is to go by.
func runtimeVersion(rt string) string {
	if out, err := exec.Command("docker", "version", "--format", "{{.Server.Platform.Name}}").Output(); err == nil {
		if name := strings.TrimSpace(string(out)); strings.HasPrefix(name, "Docker Desktop") {
			if v := versionRE.FindString(name); v != "" {
				return v
			}
		}
	}
	var cmd []string
	switch tableRow(rt) {
	case "Colima":
		cmd = []string{"colima", "version"}
	case "OrbStack":
		cmd = []string{"orbctl", "version"}
	case "Podman machine":
		cmd = []string{"podman", "version", "--format", "{{.Server.Version}}"}
	}
	if cmd != nil {
		if out, err := exec.Command(cmd[0], cmd[1:]...).Output(); err == nil {
			if v := versionRE.FindString(string(out)); v != "" {
				return v
			}
		}
	}
	out, _ := exec.Command("docker", "version", "--format", "{{.Server.Version}}").Output()
	return "engine " + strings.TrimSpace(string(out))
}

// tableRow is the row of the container runtime page's runtime table
// (site/src/content/docs/guides/running/container-runtime.md) for docker context
// rt, or "" when it has none.
func tableRow(rt string) string {
	switch {
	case rt == "desktop-linux":
		return "Docker Desktop"
	case strings.HasPrefix(rt, "colima"):
		return "Colima"
	case rt == "orbstack":
		return "OrbStack"
	case strings.Contains(rt, "podman"):
		return "Podman machine"
	}
	return ""
}

// requireDoctor fails t unless every line in want appears in doctor's
// output, whatever it exits with: a check that fails elsewhere on the
// host is not this caller's concern.
func requireDoctor(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Fatalf("groundfog doctor does not report %q:\n%s", w, out)
		}
	}
}

// ---- Clients ----

// requireTools fails t, naming every tool in names that is not on PATH.
func requireTools(t *testing.T, names ...string) {
	t.Helper()
	var missing []string
	for _, n := range names {
		if _, err := exec.LookPath(n); err != nil {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("not on PATH: %s", strings.Join(missing, ", "))
	}
}

// clients runs the host's clients in an environment of their own: a
// gcloud configuration with the default principal's token, and a
// kubeconfig of their own, under the variables `groundfog env` printed.
type clients struct {
	dir  string
	vars map[string]string
}

func newClients(t *testing.T) *clients {
	t.Helper()
	dir := t.TempDir()
	// Under Python 3.12, gcloud storage cp matches no file for a path
	// with 8.3 short names (RUNNER~1).
	if d, err := filepath.EvalSymlinks(dir); err == nil {
		dir = d
	}
	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("owner"), 0o600); err != nil {
		t.Fatal(err)
	}
	return &clients{dir: dir, vars: map[string]string{
		"CLOUDSDK_CONFIG":                                 filepath.Join(dir, "gcloud"),
		"CLOUDSDK_CORE_PROJECT":                           project,
		"CLOUDSDK_CORE_DISABLE_PROMPTS":                   "1",
		"CLOUDSDK_CORE_DISABLE_USAGE_REPORTING":           "1",
		"CLOUDSDK_COMPONENT_MANAGER_DISABLE_UPDATE_CHECK": "1",
		"CLOUDSDK_AUTH_ACCESS_TOKEN_FILE":                 token,
		"KUBECONFIG":                                      filepath.Join(dir, "kubeconfig"),
	}}
}

// load takes in the variables `groundfog env` printed, as eval or
// Invoke-Expression would, keeping the clients' own configuration.
func (c *clients) load(env map[string]string) {
	for k, v := range env {
		switch k {
		case "CLOUDSDK_CONFIG", "CLOUDSDK_CORE_PROJECT", "KUBECONFIG":
			continue
		}
		c.vars[k] = v
	}
}

// environ is the clients' environment, without the variables in unset.
func (c *clients) environ(unset ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if _, ok := c.vars[k]; !ok && !slices.Contains(unset, k) {
			env = append(env, kv)
		}
	}
	for k, v := range c.vars {
		if !slices.Contains(unset, k) {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// run runs a client and fails t on error.
func (c *clients) run(t *testing.T, ctx context.Context, bin string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = c.environ()
	cmd.Dir = c.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", bin, strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// kubeconfig writes cluster's kubeconfig from the API gateway's
// /container/_emu/kubeconfig to the clients' KUBECONFIG, which needs no
// gke-gcloud-auth-plugin.
func (c *clients) kubeconfig(t *testing.T, cluster string) {
	t.Helper()
	u := "http://" + c.vars["GROUNDFOG_GATEWAY"] + "/container/_emu/kubeconfig?cluster=projects/" + project + "/locations/" + zone + "/clusters/" + cluster
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	kubeconfig, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d %s", u, resp.StatusCode, kubeconfig)
	}
	if err := os.WriteFile(c.vars["KUBECONFIG"], kubeconfig, 0o600); err != nil {
		t.Fatal(err)
	}
}

// lbService deploys nginx behind LoadBalancer Service web on port 80, as
// the checklist does, and returns the Service's ingress IP.
func (c *clients) lbService(t *testing.T, ctx context.Context) string {
	t.Helper()
	c.run(t, ctx, "kubectl", "create", "deployment", "web", "--image=nginx:1.29-alpine")
	c.run(t, ctx, "kubectl", "expose", "deployment", "web", "--type=LoadBalancer", "--port=80")
	var ip string
	hosttest.Eventually(t, 3*time.Minute, "an EXTERNAL-IP for Service web", func() bool {
		ip = c.run(t, ctx, "kubectl", "get", "service", "web", "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
		return ip != ""
	}, func() string { return c.run(t, ctx, "kubectl", "get", "service", "web", "-o", "wide") })
	return ip
}

// ---- Checks from the host ----

// getBody waits for url to answer 200 with a body containing want, and
// returns the body.
func getBody(t *testing.T, url, want string) string {
	t.Helper()
	var body string
	hosttest.Eventually(t, 2*time.Minute, want+" at "+url, func() bool {
		resp, err := (&http.Client{Timeout: 5 * time.Second}).Get(url)
		if err != nil {
			body = err.Error()
			return false
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		body = string(b)
		return resp.StatusCode == http.StatusOK && strings.Contains(body, want)
	}, func() string { return "last answer: " + body })
	return body
}

// pgConnect connects to PostgreSQL at addr as postgres with password pw.
func pgConnect(t *testing.T, ctx context.Context, addr string) *pgx.Conn {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		host, port = addr, "5432"
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, fmt.Sprintf("host=%s port=%s user=postgres password=pw dbname=postgres sslmode=disable", host, port))
	if err != nil {
		t.Fatalf("connecting to %s: %v", addr, err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

// selectOne runs `select 1` on conn.
func selectOne(t *testing.T, ctx context.Context, conn *pgx.Conn, what string) {
	t.Helper()
	var n int
	if err := conn.QueryRow(ctx, "select 1").Scan(&n); err != nil || n != 1 {
		t.Fatalf("select 1 on %s: %d, %v", what, n, err)
	}
}

// loopbackAlias reports whether addr's host is a 127.0.0.x other than
// 127.0.0.1.
func loopbackAlias(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host).To4()
	return ip != nil && ip[0] == 127 && ip[1] == 0 && ip[2] == 0 && ip[3] > 1
}

// inRange reports whether addr's port lies in "LO-HI".
func inRange(addr, r string) bool {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	var p, lo, hi int
	fmt.Sscan(port, &p)
	if _, err := fmt.Sscanf(r, "%d-%d", &lo, &hi); err != nil {
		return false
	}
	return p >= lo && p <= hi
}

// just runs a just recipe from the repository's root, streaming its output.
func just(t *testing.T, ctx context.Context, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(ctx, "just", args...)
	cmd.Dir = repo
	stream(t, cmd)
}

// stream runs cmd with its output, stderr too, on os.Stdout, which takes
// it to the terminal and the step's log, and fails t on error.
func stream(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v", strings.Join(cmd.Args, " "), err)
	}
}
