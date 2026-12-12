package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGeneratedPagesCurrent: the docs site's generated reference matches
// the command tree, the Admin API's OpenAPI document and the config keys
// it is generated from (#1326), so a change to a flag, an Admin API
// operation or a config key updates the site in the same pull request.
func TestGeneratedPagesCurrent(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	want, err := pages(root)
	if err != nil {
		t.Fatal(err)
	}
	for path, b := range want {
		have, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(have, b) {
			t.Errorf("%s is stale: run `just site-docs` and commit it", path)
		}
	}
}

func TestText(t *testing.T) {
	for in, want := range map[string]string{
		"data dir <instance>":                   "data dir &lt;instance&gt;",
		"in `groundfog link discover`, a_b *c*": "in `groundfog link discover`, a\\_b \\*c\\*",
		"keep `<x>` as code":                    "keep `<x>` as code",
		"unclosed ` <y>":                        "unclosed ` &lt;y&gt;",
	} {
		if got := text(in); got != want {
			t.Errorf("text(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestKebab(t *testing.T) {
	for in, want := range map[string]string{
		"gkeMaxNodes":               "gke-max-nodes",
		"iUnderstandThisIsInsecure": "i-understand-this-is-insecure",
		"bind":                      "bind",
	} {
		if got := kebab(in); got != want {
			t.Errorf("kebab(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCLIReferenceCoversEveryCommand: no available command is left out.
func TestCLIReferenceCoversEveryCommand(t *testing.T) {
	page, err := pages(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	s := string(page[cliPage])
	for _, c := range []string{"groundfog start", "groundfog time advance", "groundfog link pair", "groundfog ca install"} {
		if !strings.Contains(s, "# "+c+"\n") {
			t.Errorf("%s has no heading for %s", cliPage, c)
		}
	}
}
