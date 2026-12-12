//go:build compat

package compat

import (
	"bufio"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"testing"

	"groundfog.dev/internal/emu"
	"groundfog.dev/internal/escapeguard"
)

// SDK library versions the universe probes and the flows install into the
// compat cache. pinDate pins the rest of each dependency tree: pip and npm
// install only releases published before it, so a new release of a library
// the pins depend on (google-gax 6.18.0 changed Node's universe check)
// waits for someone to move the date. Move it with the pins.
const pinDate = "2026-12-08T12:00:00Z"

var (
	pythonPins = []string{"google-auth==2.62.0", "google-cloud-storage==3.17.1", "google-cloud-pubsub==2.43.0"}
	nodePins   = []string{"@google-cloud/pubsub@6.3.2", "@google-cloud/storage@8.4.0"}
)

// pinDir is the cache directory for a set of pinned packages.
func pinDir(t *testing.T, kind string, pins []string) string {
	sum := sha256.Sum256([]byte(strings.Join(pins, "\n")))
	return filepath.Join(cacheDir(t), kind+"-"+hex.EncodeToString(sum[:])[:12])
}

// pythonLibs returns a Python interpreter with pythonPins installed,
// creating the virtual environment once, or calls missing.
func pythonLibs(t *testing.T) string {
	t.Helper()
	py, bin := "python3", filepath.Join("bin", "python")
	if goruntime.GOOS == "windows" {
		py, bin = "python", filepath.Join("Scripts", "python.exe")
	}
	py = onPath(t, py)
	logVersion(t, py, "--version")
	// The venv links to py, so a cache restored where another interpreter
	// runs (a newer setup-python patch) needs a venv of its own.
	ver, _ := exec.Command(py, "--version").CombinedOutput()
	dir := pinDir(t, "python", append([]string{py, string(ver), pinDate}, pythonPins...))
	bin = filepath.Join(dir, bin)
	if _, err := os.Stat(filepath.Join(dir, ".done")); err == nil {
		return bin
	}
	_ = os.RemoveAll(dir)
	if out, err := exec.Command(py, "-m", "venv", dir).CombinedOutput(); err != nil {
		missing(t, "python3 -m venv: %v\n%s", err, out)
	}
	if out, err := exec.Command(bin, append([]string{"-m", "pip", "install", "-q", "--uploaded-prior-to=" + pinDate}, pythonPins...)...).CombinedOutput(); err != nil {
		missing(t, "pip install: %v\n%s", err, out)
	}
	_ = os.WriteFile(filepath.Join(dir, ".done"), nil, 0o644)
	return bin
}

// nodeLibs returns node and a node_modules directory with nodePins
// installed, installing them once, or calls missing.
func nodeLibs(t *testing.T) (node, modules string) {
	t.Helper()
	node, npm := onPath(t, "node"), onPath(t, "npm")
	logVersion(t, node, "--version")
	dir := pinDir(t, "node", append([]string{pinDate}, nodePins...))
	modules = filepath.Join(dir, "node_modules")
	if _, err := os.Stat(filepath.Join(dir, ".done")); err == nil {
		return node, modules
	}
	_ = os.RemoveAll(dir)
	if out, err := exec.Command(npm, append([]string{"install", "--silent", "--before=" + pinDate, "--prefix", dir}, nodePins...)...).CombinedOutput(); err != nil {
		missing(t, "npm install: %v\n%s", err, out)
	}
	_ = os.WriteFile(filepath.Join(dir, ".done"), nil, 0o644)
	return node, modules
}

// withEnv returns env without the unset variables and with set applied.
func withEnv(env []string, set map[string]string, unset ...string) []string {
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		_, replaced := set[k]
		return replaced || slices.Contains(unset, k)
	})
	for k, v := range set {
		out = append(out, k+"="+v)
	}
	return out
}

// emulatorKey creates a service account and returns the path of a JSON key
// the emulator issued for it.
func emulatorKey(t *testing.T, e *emulator, accountID string) string {
	t.Helper()
	call := func(path string, body any) []byte {
		return ownerCall(t, e, "POST", "/iam/v1/projects/"+project+path, body)
	}
	sa := accountID + "@" + project + ".iam.gserviceaccount.com"
	call("/serviceAccounts", map[string]string{"accountId": accountID})
	var key struct{ PrivateKeyData string }
	if err := json.Unmarshal(call("/serviceAccounts/"+sa+"/keys", map[string]any{}), &key); err != nil {
		t.Fatal(err)
	}
	kf, err := base64.StdEncoding.DecodeString(key.PrivateKeyData)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), accountID+".json")
	if err := os.WriteFile(p, kf, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// probeResults runs a probe script from sdk/ and returns each case's
// output line ("OK ..." or "ERR ...") by case name, and the hosts the
// Escape guard refused.
func probeResults(t *testing.T, e *emulator, env []string, bin string, args ...string) (map[string]string, []string) {
	t.Helper()
	out, escaped, err := e.exec(env, bin, args...)
	got := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if name, rest, ok := strings.Cut(sc.Text(), " "); ok && (strings.HasPrefix(rest, "OK") || strings.HasPrefix(rest, "ERR")) {
			got[name] = rest
		}
	}
	if err != nil && len(got) == 0 {
		t.Fatalf("%s: %v\n%s", filepath.Base(bin), err, out)
	}
	return got, escaped
}

// expectProbe checks that a case succeeded (want "OK", or "OK <result>"
// for a particular result) or failed with an error containing want.
func expectProbe(t *testing.T, got map[string]string, name, want string) {
	t.Helper()
	r, ok := got[name]
	success := want == "OK" || strings.HasPrefix(want, "OK ")
	switch {
	case !ok:
		t.Errorf("%s: no result", name)
	case success && !strings.HasPrefix(r, want):
		t.Errorf("%s: want %s, got %s", name, want, r)
	case !success && (!strings.HasPrefix(r, "ERR") || !strings.Contains(r, want)):
		t.Errorf("%s: want an error containing %q, got %s", name, want, r)
	}
}

// testUniverse covers #215: emulator keys and GOOGLE_CLOUD_UNIVERSE_DOMAIN
// put gcloud and the client libraries in the Invalid universe. The probes
// pin down the per-library behaviour the docs site documents. It also covers
// #244: the metadata server puts host processes in the Invalid universe,
// so Python google-auth skips its Regional Access Boundary lookup.
func testUniverse(t *testing.T, e *emulator) {
	const mismatch = "does not match the universe domain found in the credentials (groundfog.invalid)"
	const noOverride = "pubsub.groundfog.invalid"
	// rabHost is where Python google-auth looks up a Regional Access
	// Boundary for credentials in Google's universe.
	const rabHost = "iamcredentials.googleapis.com"

	t.Run("gcloud-key", func(t *testing.T) {
		g := onPath(t, "gcloud")
		key := emulatorKey(t, e, "universe-gcloud")
		// A fresh configuration without the token file, so gcloud uses
		// only the key.
		env := withEnv(e.env, map[string]string{"CLOUDSDK_CONFIG": t.TempDir()}, "CLOUDSDK_AUTH_ACCESS_TOKEN_FILE")
		for _, args := range [][]string{
			{"auth", "activate-service-account", "--key-file=" + key},
			{"pubsub", "topics", "list"},
		} {
			out, escaped, err := e.exec(env, g, args...)
			for _, h := range escaped {
				t.Errorf("gcloud %s: %s", args[0], escapeguard.DescribeGcloud(h))
			}
			if err != nil {
				t.Fatalf("gcloud %s: %v\n%s", strings.Join(args, " "), err, out)
			}
		}
	})

	t.Run("python", func(t *testing.T) {
		py := pythonLibs(t)
		key := emulatorKey(t, e, "universe-python")
		env := withEnv(e.env, map[string]string{
			"GOOGLE_APPLICATION_CREDENTIALS": key,
			// The Python storage client needs a scheme here, which
			// `groundfog env` leaves out.
			"STORAGE_EMULATOR_HOST": "http://" + e.vars["STORAGE_EMULATOR_HOST"],
		})
		got, escaped := probeResults(t, e, env, py, "-I", "sdk/universe.py", key, project, "1")
		expectProbe(t, got, "storage-adc", "OK")
		expectProbe(t, got, "storage-explicit", mismatch)
		expectProbe(t, got, "storage-explicit-universe", "OK")
		expectProbe(t, got, "metadata", "OK "+emu.InvalidUniverse)
		expectProbe(t, got, "pubsub-emulator", "OK")
		// Behind the Escape guard, the guard refuses what DNS would
		// otherwise fail, which also shows that it sees Python's requests.
		expectProbe(t, got, "pubsub-no-override", "proxy returned response code 403")
		if want := []string{noOverride}; !slices.Equal(escaped, want) {
			t.Errorf("the Escape guard refused %v, want %v", escaped, want)
		}

		// The canary: in Google's universe, the guard refuses the lookup
		// that the metadata case above must not make.
		got, escaped = probeResults(t, e, env, py, "-I", "sdk/universe.py", key, project, "1", "canary")
		expectProbe(t, got, "metadata-google-universe", "OK googleapis.com")
		if want := []string{rabHost}; !slices.Equal(escaped, want) {
			t.Errorf("canary: the Escape guard refused %v, want %v", escaped, want)
		}
	})

	t.Run("node", func(t *testing.T) {
		node, modules := nodeLibs(t)
		key := emulatorKey(t, e, "universe-node")
		env := withEnv(e.env, map[string]string{"GOOGLE_APPLICATION_CREDENTIALS": key, "NODE_PATH": modules})
		got, _ := probeResults(t, e, env, node, "sdk/universe.js", project, "1")
		// From google-gax 6.18.0 the key's universe is compared with
		// GOOGLE_CLOUD_UNIVERSE_DOMAIN, and not at all on the emulator's
		// insecure channel, so emulator mode needs no universeDomain.
		expectProbe(t, got, "pubsub-emulator", "OK")
		expectProbe(t, got, "pubsub-emulator-universe", "OK")
		expectProbe(t, got, "pubsub-emulator-no-env", "OK")
		expectProbe(t, got, "pubsub-no-override", noOverride)
	})

	// #243: in "always" mode a Go client dials the mTLS endpoint, which no
	// universe covers. The probe runs behind the Escape guard, so the
	// refused host says where it went.
	t.Run("go-mtls", func(t *testing.T) {
		if got := e.vars["GOOGLE_API_USE_MTLS_ENDPOINT"]; got != "never" {
			t.Fatalf("groundfog env: GOOGLE_API_USE_MTLS_ENDPOINT=%q, want never", got)
		}
		bin := filepath.Join(t.TempDir(), exe("universego"))
		if out, err := exec.Command("go", "build", "-tags", "compat", "-o", bin, "./sdk/universego").CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		for _, c := range []struct {
			name, mode, want string
		}{
			// The shell set "always" before `eval "$(groundfog env)"`.
			{"groundfog-env", "never", noOverride},
			// The shell set it after: the gap the docs site documents.
			{"always", "always", "pubsub.mtls.googleapis.com"},
		} {
			env := withEnv(e.env, map[string]string{"GOOGLE_API_USE_MTLS_ENDPOINT": c.mode}, "PUBSUB_EMULATOR_HOST")
			out, escaped, _ := e.exec(append(env, e.guard.Env()...), bin, project)
			if !slices.Equal(escaped, []string{c.want}) {
				t.Errorf("%s: the Escape guard refused %v, want [%s]; the probe said: %s", c.name, escaped, c.want, out)
			}
		}
	})

	// #246: unlike Go, google-gax builds the mTLS host by replacing
	// googleapis.com in a service path made from the universe, so in the
	// Invalid universe "always" changes nothing and the client stays on
	// the unresolvable host.
	t.Run("node-mtls", func(t *testing.T) {
		node, modules := nodeLibs(t)
		key := emulatorKey(t, e, "universe-node-mtls")
		for _, c := range []struct {
			name    string
			set     map[string]string
			want    string   // in the probe's error
			refused []string // by the Escape guard
		}{
			{"groundfog-env", nil, "", []string{noOverride}},
			{"always", map[string]string{"GOOGLE_API_USE_MTLS_ENDPOINT": "always"}, "", []string{noOverride}},
			// gax refuses before it dials.
			{"client-certificate", map[string]string{"GOOGLE_API_USE_CLIENT_CERTIFICATE": "true"}, "mTLS is not supported outside of googleapis.com universe domain", nil},
		} {
			set := map[string]string{"GOOGLE_APPLICATION_CREDENTIALS": key, "NODE_PATH": modules}
			maps.Copy(set, c.set)
			env := withEnv(e.env, set, "PUBSUB_EMULATOR_HOST", "CLOUDSDK_API_ENDPOINT_OVERRIDES_PUBSUB")
			out, escaped, _ := e.exec(append(env, e.guard.Env()...), node, "sdk/universemtls.js", project, c.name)
			if !slices.Equal(escaped, c.refused) {
				t.Errorf("%s: the Escape guard refused %v, want %v; the probe said: %s", c.name, escaped, c.refused, out)
			}
			if !strings.Contains(out, "pubsub-no-override ERR") || !strings.Contains(out, c.want) {
				t.Errorf("%s: want an error containing %q, the probe said: %s", c.name, c.want, out)
			}
		}
	})
}
