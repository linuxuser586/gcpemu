package ar

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/linuxuser586/gcpemu/internal/apierr"
	"github.com/linuxuser586/gcpemu/internal/emu"
)

// FR-AR-003 registry authentication.

// ownerToken is the token the gateway middleware takes as no credentials,
// the Default principal (the Pub/Sub emulator convention). The token
// endpoint hands it to loopback callers without credentials, at every IAM
// level; a LAN listener never takes it (ADR 0095).
const ownerToken = "owner"

// upstreamFetchHeader marks the registry's own requests to an upstream
// registry (mirror and remote-repository pull-through), with a value
// random per Service (upstreamClient.mark). When an upstream address
// reaches this registry (selfHost misses an alias such as 0.0.0.0, or a
// host address of a registry bound to every interface), such a request
// carries no credentials or the owner token, which must not make it the
// Default principal (ADR 0095): it would serve any repository past the
// original caller's IAM check. Another Instance's fetches carry another
// value and are served as usual, so one Instance's registry can be
// another's upstream. A client that copies the value only makes itself
// stricter.
const upstreamFetchHeader = "Gcpemu-Upstream-Fetch"

var errBadCredentials = errors.New("invalid username or password")

// accessTokenUser reports whether user is a Basic user name whose password
// is an OAuth2 access token: oauth2accesstoken (manual `docker login`),
// _token, _dcgcloud_token (gcloud's credential helper) and
// _dcgcr_<version>_token (docker-credential-gcr and Trivy's Google
// provider, #1356), whose version text must not be empty.
func accessTokenUser(user string) bool {
	switch user {
	case "oauth2accesstoken", "_token", "_dcgcloud_token":
		return true
	}
	const prefix, suffix = "_dcgcr_", "_token"
	return len(user) > len(prefix)+len(suffix) && strings.HasPrefix(user, prefix) && strings.HasSuffix(user, suffix)
}

// withRegistryAuth runs before the shared middleware: it validates Basic
// credentials and rewrites them into an equivalent Bearer token so the
// middleware resolves and logs the real principal.
func (s *Service) withRegistryAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, ok := r.BasicAuth(); ok {
			tok, err := s.basicToToken(r.Context(), user, pass)
			if err != nil {
				s.refuse(w, r, err, "", "")
				return
			}
			r.Header.Set("Authorization", "Bearer "+tok)
		} else if h := r.Header.Get("Authorization"); h != "" {
			if err := s.otherCredentials(r, h); err != nil {
				name, action := challengeScope(r)
				s.refuse(w, r, err, name, action)
				return
			}
		}
		if m := r.Header.Get(upstreamFetchHeader); m != "" && m == s.upstream.mark && anonymous(r) {
			w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
			writeRegError(w, regErr(http.StatusUnauthorized, "UNAUTHORIZED", "the registry's own upstream fetch is never the Default principal"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// refuse answers a request whose Credentials failed with err: a registry
// error as it is, otherwise a challenge naming the repository name and
// action, if any.
func (s *Service) refuse(w http.ResponseWriter, r *http.Request, err error, name, action string) {
	w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
	if re := (*regError)(nil); errors.As(err, &re) {
		writeRegError(w, re)
		return
	}
	s.challenge(w, r, name, action)
}

// otherCredentials handles Credentials h that are not valid Basic (#1261).
// A Bearer token, whatever the scheme's case, is rewritten as "Bearer "
// so the gateway middleware, which matches only that and "bearer ",
// resolves it. Anything else has failed, and so has a token no one issued
// on loopback under enforce (refused with errBadCredentials); a LAN
// listener's guard authenticates tokens itself. Elsewhere failed
// Credentials stay the Default principal's.
func (s *Service) otherCredentials(r *http.Request, h string) error {
	tok, ok := cutBearer(h)
	if !ok {
		if s.refuseBadCredentials(r.Context()) {
			return errBadCredentials
		}
		return nil
	}
	r.Header.Set("Authorization", "Bearer "+tok)
	if !s.enforcing() || isLAN(r.Context()) || tok == ownerToken {
		return nil
	}
	if _, err := s.env.Auth.Authenticate(r.Context(), tok); err != nil {
		if !errors.Is(err, emu.ErrUnknownToken) {
			return unavailable(err)
		}
		return errBadCredentials
	}
	return nil
}

// basicToToken validates Basic credentials and returns a bearer token for
// them. The owner token is the Default principal, except on a LAN listener.
// Invalid credentials are refused under enforce and on a LAN listener
// (refuseBadCredentials); otherwise they fall back to the Default principal.
// An access token only a Linked Instance that cannot be reached might
// have issued is neither: it is refused as unavailable (unavailable).
func (s *Service) basicToToken(ctx context.Context, user, pass string) (string, error) {
	switch {
	case accessTokenUser(user):
		if pass == ownerToken && !isLAN(ctx) {
			return ownerToken, nil
		}
		_, err := s.env.Auth.Authenticate(ctx, pass)
		if err == nil {
			return pass, nil
		}
		if !errors.Is(err, emu.ErrUnknownToken) {
			return "", unavailable(err)
		}
	case user == "_json_key" || user == "_json_key_base64":
		key := pass
		if user == "_json_key_base64" {
			b, err := base64.StdEncoding.DecodeString(pass)
			if err != nil {
				break
			}
			key = string(b)
		}
		if tok, err := s.keyToken(ctx, key); err == nil {
			return tok, nil
		}
	}
	if s.refuseBadCredentials(ctx) {
		return "", errBadCredentials
	}
	return ownerToken, nil
}

// keyToken verifies a service account key JSON against the iam service and
// mints an access token for the account.
func (s *Service) keyToken(ctx context.Context, keyJSON string) (string, error) {
	var k struct {
		Type        string `json:"type"`
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal([]byte(keyJSON), &k); err != nil || k.ClientEmail == "" || k.PrivateKey == "" {
		return "", errBadCredentials
	}
	svc, ok := s.env.Lookup("iam")
	if !ok {
		return "", errBadCredentials
	}
	keys, ok := svc.(emu.ServiceAccountKeys)
	if !ok {
		return "", errBadCredentials
	}
	priv, err := parseRSAKey(k.PrivateKey)
	if err != nil {
		return "", errBadCredentials
	}
	pubs, err := keys.PublicKeys(ctx, k.ClientEmail)
	if err != nil {
		return "", errBadCredentials
	}
	for _, pub := range pubs {
		if pub.N.Cmp(priv.N) == 0 && pub.E == priv.E {
			tok, _, err := keys.AccessToken(ctx, emu.Principal("serviceAccount:"+k.ClientEmail))
			return tok, err
		}
	}
	return "", errBadCredentials
}

func parseRSAKey(p string) (*rsa.PrivateKey, error) {
	blk, _ := pem.Decode([]byte(p))
	if blk == nil {
		return nil, errBadCredentials
	}
	if k, err := x509.ParsePKCS8PrivateKey(blk.Bytes); err == nil {
		if rk, ok := k.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, errBadCredentials
	}
	return x509.ParsePKCS1PrivateKey(blk.Bytes)
}

// token implements the registry token endpoint (GET or POST /v2/token).
// Credentials were already validated and rewritten by withRegistryAuth.
// On an --ar-bind listener it also authenticates the token it is about to
// return, Bearer or refresh_token, with the guard's own check (#1262).
func (s *Service) token(w http.ResponseWriter, r *http.Request) {
	tok := ""
	if v, ok := cutBearer(r.Header.Get("Authorization")); ok {
		tok = v
	}
	if r.Method == http.MethodPost && tok == "" {
		_ = r.ParseForm()
		switch r.PostForm.Get("grant_type") {
		case "password":
			t, err := s.basicToToken(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"))
			if re := (*regError)(nil); errors.As(err, &re) {
				writeRegError(w, re)
				return
			}
			if err != nil {
				writeRegError(w, regErr(http.StatusUnauthorized, "UNAUTHORIZED", "%v", err))
				return
			}
			tok = t
		case "refresh_token":
			tok = r.PostForm.Get("refresh_token")
		}
	}
	if isLAN(r.Context()) {
		// No challenge here: the client is already at the token endpoint.
		if err := s.authenticateLAN(r.Context(), tok); err != nil {
			if re := (*regError)(nil); errors.As(err, &re) {
				writeRegError(w, re)
				return
			}
			writeRegError(w, regErr(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"))
			return
		}
	} else if tok == "" || tok == ownerToken {
		if emu.WorkloadCaller(r.Context()) && s.enforcing() {
			// A Workload caller is never the Default principal under
			// enforce (ADR 0092).
			writeRegError(w, regErr(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"))
			return
		}
		tok = ownerToken
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":        tok,
		"access_token": tok,
		"expires_in":   3600,
		"issued_at":    s.env.Clock.Now().UTC().Format(time.RFC3339),
	})
}

// unavailable is the registry's error for an access token Authenticate
// could not verify for want of a Linked Instance (ADR 0027), naming it.
func unavailable(err error) *regError {
	return regErr(http.StatusServiceUnavailable, "UNAVAILABLE", "%s", apierr.From(err).Message)
}

// cutBearer returns the token of a Bearer Authorization header, matching
// the scheme case-insensitively (RFC 9110). An empty token is none.
func cutBearer(h string) (string, bool) {
	const p = "Bearer "
	if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
		return h[len(p):], true
	}
	return "", false
}
