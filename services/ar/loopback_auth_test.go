package ar_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"cloud.google.com/go/iam/apiv1/iampb"
	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"github.com/linuxuser586/gcpemu/emutest"
	"github.com/linuxuser586/gcpemu/internal/config"
	"github.com/linuxuser586/gcpemu/internal/emu"
)

// FR-AR-003, ADR 0095: on the loopback listener a request without
// credentials, or with the owner token, is the Default principal at every
// IAM level, as on the API gateway; credentials that fail are refused
// only under enforce. The --ar-bind listener (and LANHandler, which
// --gfe-bind serves) takes neither, at any level (ADR 0011).
func TestRegistryDefaultPrincipalByListener(t *testing.T) {
	for _, mode := range []string{config.IAMOff, config.IAMAudit, config.IAMEnforce} {
		t.Run(mode, func(t *testing.T) {
			e := start(t, emutest.WithIAMMode(mode), emutest.WithConfig(func(c *config.Config) { c.ARBind = []string{"127.0.0.1"} }))
			e.createRepo(testLoc, "images")
			img, _ := random.Image(128, 1)
			tok := e.accessToken()
			if err := remote.Write(e.ref(testProject+"/images/app:v1"), img, remote.WithAuth(&authn.Basic{Username: "oauth2accesstoken", Password: tok})); err != nil {
				t.Fatalf("push with an access token: %v", err)
			}
			lan := e.inst.Endpoint("ar-lan")
			hc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: e.inst.Internal().Env.CA.Pool()}}}
			listeners := []struct {
				name string
				base string
				lan  bool
			}{
				{"loopback", "http://" + e.registry(), false},
				{"ar-bind", "https://" + lan, true},
			}
			creds := []struct {
				name string
				set  func(*http.Request)
				// ok on loopback; on a LAN listener only lanOK is.
				ok, lanOK bool
			}{
				{"none", func(*http.Request) {}, true, false},
				{"bearer owner", func(r *http.Request) { r.Header.Set("Authorization", "Bearer owner") }, true, false},
				{"basic owner", func(r *http.Request) { r.SetBasicAuth("oauth2accesstoken", "owner") }, true, false},
				{"unknown bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer not-a-token") }, mode != config.IAMEnforce, false},
				{"unknown basic", func(r *http.Request) { r.SetBasicAuth("oauth2accesstoken", "not-a-token") }, mode != config.IAMEnforce, false},
				// #1356: docker-credential-gcr's user name.
				{"dcgcr access token", func(r *http.Request) { r.SetBasicAuth("_dcgcr_2_0_0_token", tok) }, true, true},
				{"dcgcr owner", func(r *http.Request) { r.SetBasicAuth("_dcgcr_2_0_0_token", "owner") }, true, false},
				{"unknown dcgcr", func(r *http.Request) { r.SetBasicAuth("_dcgcr_2_0_0_token", "not-a-token") }, mode != config.IAMEnforce, false},
			}
			for _, l := range listeners {
				for _, c := range creds {
					req, _ := http.NewRequest(http.MethodGet, l.base+"/v2/"+testProject+"/images/app/manifests/v1", nil)
					req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
					c.set(req)
					resp, err := hc.Do(req)
					if err != nil {
						t.Fatal(err)
					}
					resp.Body.Close()
					want := http.StatusUnauthorized
					if l.lan && c.lanOK || !l.lan && c.ok {
						want = http.StatusOK
					}
					if resp.StatusCode != want {
						t.Errorf("%s, %s: manifest = %d, want %d", l.name, c.name, resp.StatusCode, want)
					}
				}
				// The token endpoint hands a caller without credentials the
				// owner token on loopback, and nothing on a LAN listener.
				resp, err := hc.Get(l.base + "/v2/token?scope=repository:" + testProject + "/images/app:pull")
				if err != nil {
					t.Fatal(err)
				}
				var tok struct{ Token, AccessToken string }
				_ = json.NewDecoder(resp.Body).Decode(&tok)
				resp.Body.Close()
				if l.lan {
					if resp.StatusCode != http.StatusUnauthorized {
						t.Errorf("%s: token without credentials = %d, want 401", l.name, resp.StatusCode)
					}
				} else if resp.StatusCode != http.StatusOK || tok.Token != "owner" {
					t.Errorf("%s: token without credentials = %d %+v, want 200 owner", l.name, resp.StatusCode, tok)
				}
				// So does the password grant with the owner token.
				form := url.Values{"grant_type": {"password"}, "username": {"oauth2accesstoken"}, "password": {"owner"}}
				if resp, err = hc.PostForm(l.base+"/v2/token", form); err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				want := http.StatusOK
				if l.lan {
					want = http.StatusUnauthorized
				}
				if resp.StatusCode != want {
					t.Errorf("%s: password grant with owner = %d, want %d", l.name, resp.StatusCode, want)
				}
			}
		})
	}
}

// Under enforce, host tools pull and push without credentials as the
// Default principal, which IAM then checks as usual: a deny policy on it
// gets the Bearer challenge, so a client can log in and retry. Credentials
// that are sent but fail are refused.
func TestRegistryEnforceWithoutCredentials(t *testing.T) {
	e := start(t, emutest.WithIAMMode(config.IAMEnforce))
	e.createRepo(testLoc, "images")
	e.createRepo(testLoc, "locked")
	def := e.inst.Internal().Config.DefaultPrincipal

	// crane push and crane digest, no credentials.
	img, _ := random.Image(128, 1)
	ref := e.ref(testProject + "/images/app:v1")
	if err := remote.Write(ref, img); err != nil {
		t.Fatalf("push without credentials: %v", err)
	}
	e.inst.Internal().Log.Clear()
	if _, err := remote.Head(ref); err != nil {
		t.Fatalf("digest without credentials: %v", err)
	}
	var logged bool
	for _, en := range e.inst.Internal().Log.Entries("ar") {
		if strings.Contains(en.Method, "/manifests/v1") && en.Status == http.StatusOK {
			logged = true
			if en.Principal != def {
				t.Errorf("logged principal = %q, want %q", en.Principal, def)
			}
		}
	}
	if !logged {
		t.Error("manifest request not in the request log")
	}

	// By a real registry hostname, as the loopback Google front end pipes it.
	req, _ := http.NewRequest(http.MethodGet, "http://"+e.registry()+"/v2/"+testProject+"/images/app/manifests/v1", nil)
	req.Host = testLoc + "-docker.pkg.dev"
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("pull by registry hostname without credentials = %d", resp.StatusCode)
	}

	// GET /v2/ still challenges, so clients fetch a token first.
	if resp, err = http.Get("http://" + e.registry() + "/v2/"); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer ") {
		t.Errorf("ping without credentials = %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}

	// A deny policy on the Default principal: challenged, not DENIED.
	parent := e.inst.GatewayURL() + "/iam/v2/policies/" + url.PathEscape("cloudresourcemanager.googleapis.com/projects/"+testProject) + "/denypolicies"
	body, _ := json.Marshal(map[string]any{"rules": []any{map[string]any{"denyRule": map[string]any{
		"deniedPrincipals":  []string{"principal://goog/subject/" + strings.TrimPrefix(def, "user:")},
		"deniedPermissions": []string{"artifactregistry.googleapis.com/repositories.uploadArtifacts"},
		"denialCondition":   map[string]any{"expression": `resource.name.endsWith("/repositories/locked")`},
	}}}})
	if resp, err = http.Post(parent+"?policyId=locked", "application/json", bytes.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create deny policy = %d", resp.StatusCode)
	}
	if resp, err = http.Post("http://"+e.registry()+"/v2/"+testProject+"/locked/app/blobs/uploads/", "", nil); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(resp.Header.Get("WWW-Authenticate"), `scope="repository:`+testProject+`/locked/app:push,pull"`) {
		t.Errorf("denied push without credentials = %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
	// An empty Bearer token is no credentials, as on the gateway.
	for _, h := range []string{"Bearer ", "bearer"} {
		req, _ := http.NewRequest(http.MethodPost, "http://"+e.registry()+"/v2/"+testProject+"/locked/app/blobs/uploads/", nil)
		req.Header.Set("Authorization", h)
		if resp, err = http.DefaultClient.Do(req); err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer ") {
			t.Errorf("denied push with Authorization %q = %d %q", h, resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
		}
	}
	if err := remote.Write(e.ref(testProject+"/locked/app:v1"), img); !isStatus(err, http.StatusUnauthorized) {
		t.Errorf("crane push to a denied repository = %v", err)
	}
	if err := remote.Write(e.ref(testProject+"/images/app:v2"), img); err != nil {
		t.Errorf("push elsewhere without credentials: %v", err)
	}

	// Credentials that fail are refused.
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	der, _ := x509.MarshalPKCS8PrivateKey(k)
	stray, _ := json.Marshal(map[string]string{
		"type": "service_account", "client_email": "nobody@" + testProject + ".iam.gserviceaccount.com",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	})
	for name, a := range map[string]authn.Authenticator{
		"unknown access token": &authn.Basic{Username: "oauth2accesstoken", Password: "not-a-token"},
		"unknown bearer":       &authn.Bearer{Token: "not-a-token"},
		"stray key":            &authn.Basic{Username: "_json_key", Password: string(stray)},
	} {
		if _, err := remote.Head(ref, remote.WithAuth(a)); !isStatus(err, http.StatusUnauthorized) {
			t.Errorf("%s: digest = %v, want 401", name, err)
		}
	}
	// And the owner token is the Default principal.
	if _, err := remote.Head(ref, remote.WithAuth(&authn.Basic{Username: "oauth2accesstoken", Password: "owner"})); err != nil {
		t.Errorf("digest as oauth2accesstoken:owner: %v", err)
	}
}

// accessToken is an access token for the Default principal from the
// emulator's IAM, which authenticates on every listener.
func (e *env) accessToken() string {
	e.t.Helper()
	return e.accessTokenFor(e.inst.Internal().Config.DefaultPrincipal)
}

// accessTokenFor is an access token for principal p from the emulator's IAM.
func (e *env) accessTokenFor(p string) string {
	e.t.Helper()
	svc, ok := e.inst.Internal().Env.Lookup("iam")
	if !ok {
		e.t.Fatal("iam service not running")
	}
	tok, _, err := svc.(emu.ServiceAccountKeys).AccessToken(e.ctx, emu.Principal(p))
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

// The registry never mirrors itself: a mirror request (path form or ns)
// or a remote repository whose upstream is a loopback address on the
// registry's port would fetch from the loopback listener without
// credentials, as the Default principal (ADR 0095), and so read any
// repository past the caller's own IAM check.
func TestRegistryRefusesToMirrorItself(t *testing.T) {
	e := start(t, emutest.WithIAMMode(config.IAMEnforce))
	e.createRepo(testLoc, "images")
	img, _ := random.Image(128, 1)
	if err := remote.Write(e.ref(testProject+"/images/app:v1"), img); err != nil {
		t.Fatal(err)
	}
	svc, _ := e.inst.Internal().Env.Lookup("iam")
	nobody, _, err := svc.(emu.ServiceAccountKeys).AccessToken(e.ctx, "serviceAccount:nobody@"+testProject+".iam.gserviceaccount.com")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := strings.Cut(e.registry(), ":")
	get := func(path string) int {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, "http://"+e.registry()+path, nil)
		req.Header.Set("Authorization", "Bearer "+nobody)
		req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := get("/v2/" + testProject + "/images/app/manifests/v1"); code != http.StatusForbidden {
		t.Fatalf("direct pull by an account without roles = %d, want 403", code)
	}
	for _, p := range []string{
		"/v2/127.0.0.1:" + port + "/" + testProject + "/images/app/manifests/v1",
		"/v2/localhost:" + port + "/" + testProject + "/images/app/manifests/v1",
		"/v2/" + testProject + "/images/app/manifests/v1?ns=localhost:" + port,
		"/v2/" + testProject + "/images/app/manifests/v1?ns=127.0.0.1:" + port,
	} {
		if code := get(p); code == http.StatusOK {
			t.Errorf("GET %s by an account without roles = 200", p)
		}
	}
	// A remote repository pointed at the registry itself serves nothing.
	if _, err := e.createModeRepo("loop", customRemote("http://127.0.0.1:"+port+"/"+testProject+"/images")); err != nil {
		t.Fatalf("create remote: %v", err)
	}
	if _, err := remote.Image(e.ref(testProject + "/loop/app:v1")); err == nil {
		t.Error("pull through a remote repository upstream of the registry itself succeeded")
	}
	// So does one that reaches it by an address selfHost can't recognise:
	// the registry's own upstream fetches are never the Default principal.
	if _, err := e.createModeRepo("loop2", customRemote("http://0.0.0.0:"+port+"/"+testProject+"/images")); err != nil {
		t.Fatalf("create remote: %v", err)
	}
	if _, err := remote.Image(e.ref(testProject + "/loop2/app:v1")); err == nil {
		t.Error("pull through a remote repository upstream of 0.0.0.0 succeeded")
	}
}

// FR-AR-003, #1261: Credentials are any non-empty Authorization header.
// On loopback under enforce, a header that is neither valid Basic nor a
// Bearer token has failed and gets the registry's challenge, never the
// Default principal; under audit and off it is the Default principal's.
// The Bearer scheme matches case-insensitively. A LAN listener refuses
// such a header at every level.
func TestRegistryUnparseableCredentials(t *testing.T) {
	for _, mode := range []string{config.IAMOff, config.IAMAudit, config.IAMEnforce} {
		t.Run(mode, func(t *testing.T) {
			e := start(t, emutest.WithIAMMode(mode), emutest.WithConfig(func(c *config.Config) { c.ARBind = []string{"127.0.0.1"} }))
			e.createRepo(testLoc, "images")
			img, _ := random.Image(128, 1)
			if err := remote.Write(e.ref(testProject+"/images/app:v1"), img); err != nil {
				t.Fatalf("push: %v", err)
			}
			tok := e.accessToken()
			enforce := mode == config.IAMEnforce
			hc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: e.inst.Internal().Env.CA.Pool()}}}
			loop, lan := "http://"+e.registry(), "https://"+e.inst.Endpoint("ar-lan")
			do := func(base, path, authz string) *http.Response {
				t.Helper()
				req, _ := http.NewRequest(http.MethodGet, base+path, nil)
				req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
				req.Header.Set("Authorization", authz)
				resp, err := hc.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				return resp
			}
			manifest := "/v2/" + testProject + "/images/app/manifests/v1"
			scope := `scope="repository:` + testProject + `/images/app:pull"`
			def := e.inst.Internal().Config.DefaultPrincipal
			for _, c := range []struct {
				authz string
				// failed: refused under enforce, else the Default principal's.
				failed bool
			}{
				{"Basic !!!", true},
				{"Token xyz", true},
				{"Bearer", true},
				{"BEARER not-a-token", true},
			} {
				e.inst.Internal().Log.Clear()
				resp := do(loop, manifest, c.authz)
				if !enforce {
					for _, en := range e.inst.Internal().Log.Entries("ar") {
						if strings.Contains(en.Method, "/manifests/v1") && en.Principal != def {
							t.Errorf("loopback %q: logged principal = %q, want the Default principal %q", c.authz, en.Principal, def)
						}
					}
				}
				if c.failed && enforce {
					if resp.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer realm=") || !strings.Contains(resp.Header.Get("WWW-Authenticate"), scope) {
						t.Errorf("loopback %q: manifest = %d %q, want 401 with the registry challenge", c.authz, resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
					}
				} else if resp.StatusCode != http.StatusOK {
					t.Errorf("loopback %q: manifest = %d, want 200", c.authz, resp.StatusCode)
				}
			}
			// BEARER and bearer authenticate as the token's Principal: an
			// account without roles, so DENIED under enforce, not challenged.
			nobody := "serviceAccount:nobody@" + testProject + ".iam.gserviceaccount.com"
			iam, _ := e.inst.Internal().Env.Lookup("iam")
			other, _, err := iam.(emu.ServiceAccountKeys).AccessToken(e.ctx, emu.Principal(nobody))
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range []string{"BEARER ", "bearer "} {
				e.inst.Internal().Log.Clear()
				resp := do(loop, manifest, h+other)
				if want := map[bool]int{true: http.StatusForbidden, false: http.StatusOK}[enforce]; resp.StatusCode != want {
					t.Errorf("loopback %q token: manifest = %d, want %d", h, resp.StatusCode, want)
				}
				for _, en := range e.inst.Internal().Log.Entries("ar") {
					if strings.Contains(en.Method, "/manifests/v1") && en.Principal != nobody {
						t.Errorf("loopback %q token: logged principal = %q, want %q", h, en.Principal, nobody)
					}
				}
			}
			// The token endpoint: refused under enforce, else the owner token.
			req, _ := http.NewRequest(http.MethodGet, loop+"/v2/token?scope=repository:"+testProject+"/images/app:pull", nil)
			req.Header.Set("Authorization", "Token xyz")
			resp, err := hc.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			var issued struct{ Token string }
			_ = json.NewDecoder(resp.Body).Decode(&issued)
			resp.Body.Close()
			if enforce {
				if resp.StatusCode != http.StatusUnauthorized {
					t.Errorf("loopback token with Token xyz = %d, want 401", resp.StatusCode)
				}
			} else if resp.StatusCode != http.StatusOK || issued.Token != "owner" {
				t.Errorf("loopback token with Token xyz = %d %q, want 200 owner", resp.StatusCode, issued.Token)
			}
			// A LAN listener refuses them at every level, and takes BEARER.
			for _, h := range []string{"Token xyz", "Bearer"} {
				if resp := do(lan, manifest, h); resp.StatusCode != http.StatusUnauthorized {
					t.Errorf("ar-bind %q: manifest = %d, want 401", h, resp.StatusCode)
				}
			}
			if resp := do(lan, manifest, "BEARER "+tok); resp.StatusCode != http.StatusOK {
				t.Errorf("ar-bind BEARER token: manifest = %d, want 200", resp.StatusCode)
			}
		})
	}
}

// #1356: docker-credential-gcr and Trivy's Google provider send the Basic
// user name _dcgcr_<version>_token, whose password is an access token as
// with oauth2accesstoken: at the token endpoint (GET and the password
// grant) and on direct registry requests, a valid token names its
// principal, which IAM then checks; the owner token is the Default
// principal; an unknown token has failed. Names that only look close,
// _dcgcr_token (no version) among them, keep failing.
func TestRegistryDcgcrUsername(t *testing.T) {
	for _, mode := range []string{config.IAMOff, config.IAMAudit, config.IAMEnforce} {
		t.Run(mode, func(t *testing.T) {
			var log lockedBuffer
			e := start(t, emutest.WithIAMMode(mode), emutest.WithLogOutput(&log))
			e.createRepo(testLoc, "images")
			img, _ := random.Image(128, 1)
			if err := remote.Write(e.ref(testProject+"/images/app:v1"), img); err != nil {
				t.Fatalf("push: %v", err)
			}
			layers, _ := img.Layers()
			digest, _ := layers[0].Digest()
			enforce := mode == config.IAMEnforce
			def := e.inst.Internal().Config.DefaultPrincipal
			reader := "user:reader@example.com"
			nobody := "serviceAccount:nobody@" + testProject + ".iam.gserviceaccount.com"
			res := "projects/" + testProject + "/locations/" + testLoc + "/repositories/images"
			if _, err := e.c.SetIamPolicy(e.ctx, &iampb.SetIamPolicyRequest{Resource: res, Policy: &iampb.Policy{
				Bindings: []*iampb.Binding{{Role: "roles/artifactregistry.reader", Members: []string{reader}}},
			}}); err != nil {
				t.Fatal(err)
			}
			readerTok, nobodyTok := e.accessTokenFor(reader), e.accessTokenFor(nobody)
			base := "http://" + e.registry()
			manifest := "/v2/" + testProject + "/images/app/manifests/v1"
			blob := "/v2/" + testProject + "/images/app/blobs/" + digest.String()

			// get answers a registry read's status and the principal the
			// request log names for it.
			get := func(path string, set func(*http.Request)) (int, string) {
				t.Helper()
				e.inst.Internal().Log.Clear()
				req, _ := http.NewRequest(http.MethodGet, base+path, nil)
				req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
				set(req)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				var principal string
				for _, en := range e.inst.Internal().Log.Entries("ar") {
					if strings.Contains(en.Method, path) {
						principal = en.Principal
					}
				}
				return resp.StatusCode, principal
			}
			basic := func(user, pass string) func(*http.Request) {
				return func(r *http.Request) { r.SetBasicAuth(user, pass) }
			}
			bearer := func(tok string) func(*http.Request) {
				return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
			}
			// token answers the token endpoint's status and token.
			token := func(do func() (*http.Response, error)) (int, string) {
				t.Helper()
				resp, err := do()
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				var got struct{ Token string }
				_ = json.NewDecoder(resp.Body).Decode(&got)
				return resp.StatusCode, got.Token
			}
			// wantReads checks that a manifest and a blob read with set are
			// answered want and name principal.
			wantReads := func(what string, set func(*http.Request), want int, principal string) {
				t.Helper()
				for _, p := range []string{manifest, blob} {
					if code, got := get(p, set); code != want || want == http.StatusOK && got != principal {
						t.Errorf("%s: GET %s = %d as %q, want %d as %q", what, p, code, got, want, principal)
					}
				}
			}

			for _, user := range []string{"_dcgcr_2_0_0_token", "_dcgcr_1_5_0_token"} {
				scope := "?scope=repository:" + testProject + "/images/app:pull"
				code, tok := token(func() (*http.Response, error) {
					req, _ := http.NewRequest(http.MethodGet, base+"/v2/token"+scope, nil)
					req.SetBasicAuth(user, readerTok)
					return http.DefaultClient.Do(req)
				})
				if code != http.StatusOK || tok == "" {
					t.Fatalf("%s: GET token = %d %q", user, code, tok)
				}
				wantReads(user+": registry token from GET", bearer(tok), http.StatusOK, reader)
				code, tok = token(func() (*http.Response, error) {
					return http.PostForm(base+"/v2/token", url.Values{"grant_type": {"password"}, "username": {user}, "password": {readerTok}})
				})
				if code != http.StatusOK || tok == "" {
					t.Fatalf("%s: password grant = %d %q", user, code, tok)
				}
				wantReads(user+": registry token from the password grant", bearer(tok), http.StatusOK, reader)
				wantReads(user+": direct", basic(user, readerTok), http.StatusOK, reader)
				wantReads(user+": owner", basic(user, "owner"), http.StatusOK, def)
				if enforce {
					wantReads(user+": unknown token", basic(user, "not-a-token"), http.StatusUnauthorized, "")
					wantReads(user+": no role", basic(user, nobodyTok), http.StatusForbidden, "")
					if code, _ := token(func() (*http.Response, error) {
						return http.PostForm(base+"/v2/token", url.Values{"grant_type": {"password"}, "username": {user}, "password": {"not-a-token"}})
					}); code != http.StatusUnauthorized {
						t.Errorf("%s: password grant with an unknown token = %d, want 401", user, code)
					}
				} else {
					wantReads(user+": unknown token", basic(user, "not-a-token"), http.StatusOK, def)
				}
			}
			if mode == config.IAMAudit {
				if l := log.String(); strings.Contains(l, "would refuse") || strings.Contains(l, "would deny") {
					t.Errorf("audit logged a would-be refusal of a permitted pull:\n%s", l)
				}
			}

			// Look-alikes are failed Credentials, as any other user name.
			for _, user := range []string{"_dcgcr_", "_dcgcr_token", "_dcgcr__token", "dcgcr_2_0_0_token", "_dcgcr_2_0_0_tokens", "x_dcgcr_2_0_0_token"} {
				if enforce {
					wantReads(user, basic(user, readerTok), http.StatusUnauthorized, "")
				} else {
					wantReads(user, basic(user, readerTok), http.StatusOK, def)
				}
			}
		})
	}
}

// lockedBuffer is a strings.Builder safe for concurrent use.
type lockedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
