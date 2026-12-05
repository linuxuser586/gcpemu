package ar_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"github.com/linuxuser586/gcpemu/emutest"
	"github.com/linuxuser586/gcpemu/internal/config"
	"github.com/linuxuser586/gcpemu/internal/frontend"
)

// ADR 0092: on the registry's workload Service endpoint, which the relays and
// proxies of GKE nodes and the Build agent reach, a request without
// credentials, or with the owner token, is a Workload caller's. Under
// enforce it gets the Bearer challenge, and the token endpoint hands such
// a caller nothing; mirror pulls, which need no credentials, still pass.
// Under audit and off it is the Default principal, as on loopback.
func TestRegistryWorkloadCallersSignIn(t *testing.T) {
	for _, mode := range []string{config.IAMOff, config.IAMAudit, config.IAMEnforce} {
		t.Run(mode, func(t *testing.T) {
			e := start(t, emutest.WithIAMMode(mode))
			e.createRepo(testLoc, "images")
			img, _ := random.Image(128, 1)
			tok := e.accessToken()
			if err := remote.Write(e.ref(testProject+"/images/app:v1"), img, remote.WithAuth(&authn.Basic{Username: "oauth2accesstoken", Password: tok})); err != nil {
				t.Fatalf("push with an access token: %v", err)
			}
			base := "http://" + e.inst.Endpoint(frontend.RegistryWorkloadEndpoint)
			if base == "http://" || base == "http://"+e.registry() {
				t.Fatalf("workload Service endpoint %q", base)
			}
			enforce := mode == config.IAMEnforce
			do := func(method, path string, set func(*http.Request)) *http.Response {
				t.Helper()
				req, _ := http.NewRequest(method, base+path, nil)
				req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
				set(req)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				return resp
			}
			challenged := func(resp *http.Response) bool {
				return resp.StatusCode == http.StatusUnauthorized && strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer ")
			}
			manifest := "/v2/" + testProject + "/images/app/manifests/v1"
			for _, c := range []struct {
				name string
				set  func(*http.Request)
			}{
				{"none", func(*http.Request) {}},
				{"bearer owner", func(r *http.Request) { r.Header.Set("Authorization", "Bearer owner") }},
				{"basic owner", func(r *http.Request) { r.SetBasicAuth("oauth2accesstoken", "owner") }},
				// #1356: docker-credential-gcr's user name.
				{"dcgcr owner", func(r *http.Request) { r.SetBasicAuth("_dcgcr_2_0_0_token", "owner") }},
			} {
				resp := do(http.MethodGet, manifest, c.set)
				if enforce && !challenged(resp) || !enforce && resp.StatusCode != http.StatusOK {
					t.Errorf("manifest, %s = %d %q", c.name, resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
				}
				if resp := do(http.MethodGet, "/v2/_catalog", c.set); enforce && !challenged(resp) || !enforce && resp.StatusCode != http.StatusOK {
					t.Errorf("catalog, %s = %d", c.name, resp.StatusCode)
				}
			}
			if resp := do(http.MethodGet, "/v2/", func(r *http.Request) { r.Header.Set("Authorization", "Bearer owner") }); enforce && !challenged(resp) || !enforce && resp.StatusCode != http.StatusOK {
				t.Errorf("ping with owner = %d", resp.StatusCode)
			}
			for _, user := range []string{"oauth2accesstoken", "_dcgcr_2_0_0_token"} {
				if resp := do(http.MethodGet, manifest, func(r *http.Request) { r.SetBasicAuth(user, tok) }); resp.StatusCode != http.StatusOK {
					t.Errorf("manifest with an access token as %s = %d", user, resp.StatusCode)
				}
			}
			// A mirror pull needs no credentials: an invalid upstream host is
			// answered as such, not challenged.
			if resp := do(http.MethodGet, "/v2/bad_host!.example/x/manifests/v1", func(*http.Request) {}); resp.StatusCode != http.StatusBadRequest {
				t.Errorf("mirror pull without credentials = %d, want 400", resp.StatusCode)
			}

			// The token endpoint hands a Workload caller without credentials
			// the owner token only outside enforce.
			for _, c := range []struct {
				name string
				get  func() (*http.Response, error)
			}{
				{"none", func() (*http.Response, error) { return http.Get(base + "/v2/token") }},
				{"bearer owner", func() (*http.Response, error) {
					req, _ := http.NewRequest(http.MethodGet, base+"/v2/token", nil)
					req.Header.Set("Authorization", "Bearer owner")
					return http.DefaultClient.Do(req)
				}},
				{"password grant owner", func() (*http.Response, error) {
					return http.PostForm(base+"/v2/token", url.Values{"grant_type": {"password"}, "username": {"oauth2accesstoken"}, "password": {"owner"}})
				}},
			} {
				resp, err := c.get()
				if err != nil {
					t.Fatal(err)
				}
				var got struct{ Token string }
				_ = json.NewDecoder(resp.Body).Decode(&got)
				resp.Body.Close()
				if enforce && (resp.StatusCode != http.StatusUnauthorized || got.Token != "") || !enforce && (resp.StatusCode != http.StatusOK || got.Token != "owner") {
					t.Errorf("token, %s = %d %q", c.name, resp.StatusCode, got.Token)
				}
			}
			for _, user := range []string{"oauth2accesstoken", "_dcgcr_2_0_0_token"} {
				resp, err := http.PostForm(base+"/v2/token", url.Values{"grant_type": {"password"}, "username": {user}, "password": {tok}})
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Errorf("password grant with an access token as %s = %d", user, resp.StatusCode)
				}
			}
		})
	}
}
