package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// goImportMeta is the tag that makes the vanity module path groundfog.dev
// resolve (#1298, #1302). `go get groundfog.dev/<pkg>` fetches
// https://groundfog.dev/<pkg>?go-get=1, which a static host answers with
// the root page or, for any other path, the 404 page: both must carry it.
var goImportMeta = regexp.MustCompile(`<meta\s+name="go-import"\s+content="groundfog\.dev git https://github\.com/groundfog-dev/groundfog"\s*/?>`)

// goImportHead is how site/astro.config.mjs declares the tag, in the head
// of every page Starlight builds, the 404 page included.
var goImportHead = regexp.MustCompile(`(?s)tag: 'meta',\s*attrs: \{\s*name: 'go-import',\s*content: 'groundfog\.dev git https://github\.com/groundfog-dev/groundfog',\s*\}`)

// TestSiteServesGoImport: the site's root page and 404 page both carry the
// go-import tag, so go get resolves groundfog.dev for the module root and
// for every package under it (#1316). The site is built (#1326), so the
// config must put the tag in every page's head, and a build in site/dist,
// when there is one, must have it on both pages; the site workflow's verify
// job checks what is deployed.
func TestSiteServesGoImport(t *testing.T) {
	config := readRepoFile(t, "site/astro.config.mjs")
	if !goImportHead.MatchString(config) {
		t.Fatal("site/astro.config.mjs: no go-import meta tag for groundfog.dev")
	}
	if !regexp.MustCompile(`head: \[\s*goImport,`).MatchString(config) {
		t.Error("site/astro.config.mjs: the go-import tag is not in Starlight's head")
	}
	for _, page := range []string{"site/dist/index.html", "site/dist/404.html"} {
		b, err := os.ReadFile("../../" + page)
		if errors.Is(err, fs.ErrNotExist) {
			continue // not built
		}
		if err != nil {
			t.Fatal(err)
		}
		if !goImportMeta.Match(b) {
			t.Errorf("%s: no go-import meta tag for groundfog.dev", page)
		}
	}
}

// TestSiteBrandAssetsMatch: the favicons the site serves are copies of the
// brand assets in docs/brand/ (#1420), so a brand change reaches the site.
func TestSiteBrandAssetsMatch(t *testing.T) {
	for site, brand := range map[string]string{
		"site/public/favicon.ico": "docs/brand/favicon.ico",
		"site/public/favicon.svg": "docs/brand/logo-tile.svg",
	} {
		if !bytes.Equal([]byte(readRepoFile(t, site)), []byte(readRepoFile(t, brand))) {
			t.Errorf("%s differs from %s: copy it again", site, brand)
		}
	}
}

// TestSiteToolsMatchConsole: the site and the Web console need the same
// Node.js and pnpm, so `just doctor`, which reads the console's pins,
// checks the site's recipes too.
func TestSiteToolsMatchConsole(t *testing.T) {
	type pkg struct {
		PackageManager string            `json:"packageManager"`
		Engines        map[string]string `json:"engines"`
	}
	var site, console pkg
	for file, p := range map[string]*pkg{"site/package.json": &site, "console/package.json": &console} {
		if err := json.Unmarshal([]byte(readRepoFile(t, file)), p); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if site.PackageManager != console.PackageManager {
		t.Errorf("site/package.json pins %q, console/package.json %q", site.PackageManager, console.PackageManager)
	}
	if site.Engines["node"] != console.Engines["node"] {
		t.Errorf("site/package.json needs node %q, console/package.json %q", site.Engines["node"], console.Engines["node"])
	}
	if strings.TrimSpace(readRepoFile(t, "site/.nvmrc")) != strings.TrimSpace(readRepoFile(t, "console/.nvmrc")) {
		t.Error("site/.nvmrc differs from console/.nvmrc")
	}
}
