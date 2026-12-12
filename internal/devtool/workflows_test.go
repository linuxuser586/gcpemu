package main

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// repoGlob returns the repository files matching patterns, as paths from
// the repository root that readRepoFile takes.
func repoGlob(t *testing.T, patterns ...string) []string {
	t.Helper()
	var files []string
	for _, pattern := range patterns {
		m, err := filepath.Glob(filepath.Join("../..", pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range m {
			rel, err := filepath.Rel("../..", f)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, filepath.ToSlash(rel))
		}
	}
	if len(files) == 0 {
		t.Fatalf("no files match %v", patterns)
	}
	return files
}

// workflowFiles are the workflows, whose token permissions ADR 0096 governs.
func workflowFiles(t *testing.T) []string {
	return repoGlob(t, ".github/workflows/*.yml", ".github/workflows/*.yaml")
}

// stepFiles are the workflows and the actions, composite or published,
// whose steps may use remote Actions (ADR 0096).
func stepFiles(t *testing.T) []string {
	return append(workflowFiles(t), repoGlob(t, ".github/actions/*/action.yml", "*/action.yml")...)
}

var (
	// usesLine is a step's uses: line, its reference and what follows it.
	usesLine = regexp.MustCompile(`^\s*(?:- )?uses:\s*(\S+)(.*)$`)
	// shaPinned is a remote Action at a full commit SHA, followed by the
	// release that SHA is, which Renovate reads and keeps up to date.
	shaPinned = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)
	// versionComment is the "# vX.Y.Z" after a pinned reference.
	versionComment = regexp.MustCompile(`^\s+# v\d+\.\d+\.\d+$`)
)

// TestWorkflowTokenReadOnly: every workflow sets its GITHUB_TOKEN's
// permissions at the top to none ({}) or to read-only scopes, so a job gets
// write access only where its own permissions block grants it (ADR 0096).
// Without the top-level block a job falls back to the repository default,
// which may be read-write.
func TestWorkflowTokenReadOnly(t *testing.T) {
	for _, file := range workflowFiles(t) {
		var doc struct {
			Permissions any `yaml:"permissions"`
		}
		if err := yaml.Unmarshal([]byte(readRepoFile(t, file)), &doc); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		switch p := doc.Permissions.(type) {
		case nil:
			t.Errorf("%s: no top-level permissions; add `permissions: contents: read` or `permissions: {}`", file)
		case map[string]any:
			for _, scope := range slices.Sorted(maps.Keys(p)) {
				level := p[scope]
				if level != "read" && level != "none" {
					t.Errorf("%s: top-level permissions grant %s: %v; widen it in the job that needs it", file, scope, level)
				}
			}
		default:
			t.Errorf("%s: top-level permissions are %v; use a map of read-only scopes or {}", file, p)
		}
	}
}

// TestActionsPinnedBySHA: every remote Action is pinned by full commit SHA
// with a "# vX.Y.Z" comment (ADR 0096), since a tag can be moved to other
// code after review and a SHA can't.
func TestActionsPinnedBySHA(t *testing.T) {
	for _, file := range stepFiles(t) {
		for i, line := range strings.Split(readRepoFile(t, file), "\n") {
			m := usesLine.FindStringSubmatch(line)
			if m == nil || strings.HasPrefix(m[1], "./") {
				continue
			}
			if !shaPinned.MatchString(m[1]) || !versionComment.MatchString(m[2]) {
				t.Errorf("%s:%d: %s is not pinned as owner/repo@<40-hex SHA> # vX.Y.Z", file, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// TestCodeQLAdvisory: CodeQL (#1310, ADR 0097) analyses Go and JS/TS on pull requests
// and weekly, outside ci.yml so ci-ok can't wait on it until its baseline is
// clean, and without secrets so it runs on fork pull requests too.
func TestCodeQLAdvisory(t *testing.T) {
	const file = ".github/workflows/codeql.yml"
	src := readRepoFile(t, file)
	var doc struct {
		On   map[string]any `yaml:"on"`
		Jobs map[string]struct {
			Strategy struct {
				Matrix struct {
					Include []struct {
						Language string `yaml:"language"`
					} `yaml:"include"`
				} `yaml:"matrix"`
			} `yaml:"strategy"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	var languages []string
	for _, job := range doc.Jobs {
		for _, inc := range job.Strategy.Matrix.Include {
			languages = append(languages, inc.Language)
		}
	}
	slices.Sort(languages)
	if want := []string{"go", "javascript-typescript"}; !slices.Equal(languages, want) {
		t.Errorf("%s: analyses %v, want %v", file, languages, want)
	}
	checkAdvisory(t, file, src, doc.On, "codeql", "CodeQL is not part of ci-ok until its baseline is clean (ADR 0097)")
}

// TestFuzzAdvisory: the fuzz workflow runs `just fuzz` on pull requests and
// weekly, with no secrets, and ci-ok doesn't wait on it; the repository
// has the 3 to 5 fuzz tests #1311 asked for, at least (ADR 0098).
func TestFuzzAdvisory(t *testing.T) {
	const file = ".github/workflows/fuzz.yml"
	src := readRepoFile(t, file)
	var doc struct {
		On map[string]any `yaml:"on"`
	}
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	if !regexp.MustCompile(`(?m)^\s+- run: just fuzz\b`).MatchString(src) {
		t.Errorf("%s: does not run just fuzz", file)
	}
	checkAdvisory(t, file, src, doc.On, "fuzz", "fuzzing is advisory (ADR 0098)")
	targets, err := fuzzTargets(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) < 3 {
		t.Errorf("%d fuzz tests, want at least 3 (#1311): %v", len(targets), targets)
	}
}

// checkAdvisory: the workflow file, src, whose on: is on, runs on pull
// requests and weekly, also for forks: on no pull_request_target and with
// no secrets. ci-ok needs no job whose name holds job, which why explains.
func checkAdvisory(t *testing.T, file, src string, on map[string]any, job, why string) {
	t.Helper()
	for _, event := range []string{"pull_request", "schedule"} {
		if _, ok := on[event]; !ok {
			t.Errorf("%s: does not run on %s", file, event)
		}
	}
	if _, ok := on["pull_request_target"]; ok {
		t.Errorf("%s: runs on pull_request_target, which gives a fork's code a write token", file)
	}
	if secretRef.MatchString(src) {
		t.Errorf("%s: uses a secret, which a fork pull request doesn't get", file)
	}
	var ci struct {
		Jobs map[string]struct {
			Needs needs `yaml:"needs"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readRepoFile(t, ".github/workflows/ci.yml")), &ci); err != nil {
		t.Fatalf("ci.yml: %v", err)
	}
	for _, need := range ci.Jobs["ci-ok"].Needs {
		if strings.Contains(strings.ToLower(need), job) {
			t.Errorf("ci-ok needs %s: %s", need, why)
		}
	}
}

// needs is a job's needs:, which is one job name or a list of them.
type needs []string

func (n *needs) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode {
		*n = needs{v.Value}
		return nil
	}
	return v.Decode((*[]string)(n))
}

// secretRef is a reference to a repository secret, as secrets.X or secrets['X'].
var secretRef = regexp.MustCompile(`secrets\s*[.\[]`)

// TestDCOJob: ci.yml's dco job checks every pull request's commits for a
// sign-off (#1312), docs-only ones included, so it has no paths filter and
// ci-ok fails when it does. It runs on pull requests alone: main's history
// is not rewritten, and the squash merge GitHub makes is not checked.
func TestDCOJob(t *testing.T) {
	const file = ".github/workflows/ci.yml"
	var ci struct {
		Jobs map[string]struct {
			If          string            `yaml:"if"`
			Needs       needs             `yaml:"needs"`
			Permissions map[string]string `yaml:"permissions"`
			Steps       []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readRepoFile(t, file)), &ci); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	dco, ok := ci.Jobs["dco"]
	if !ok {
		t.Fatalf("%s: no dco job", file)
	}
	if want := "github.event_name == 'pull_request'"; dco.If != want {
		t.Errorf("dco: if: %q, want %q, with no paths filter", dco.If, want)
	}
	if len(dco.Needs) != 0 {
		t.Errorf("dco: needs %v, want nothing, so docs-only pull requests are checked too", dco.Needs)
	}
	if dco.Permissions["pull-requests"] != "read" {
		t.Errorf("dco: permissions %v, want pull-requests: read to list the commits", dco.Permissions)
	}
	var runs bool
	for _, s := range dco.Steps {
		runs = runs || strings.HasPrefix(s.Run, "just dco ")
	}
	if !runs {
		t.Errorf("dco: no step runs just dco")
	}
	var raw struct {
		Jobs map[string]any `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readRepoFile(t, file)), &raw); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	if job, err := yaml.Marshal(raw.Jobs["dco"]); err != nil {
		t.Fatal(err)
	} else if secretRef.Match(job) {
		t.Errorf("dco: uses a secret, which a fork pull request doesn't get")
	}
	ciOK := ci.Jobs["ci-ok"]
	if !slices.Contains(ciOK.Needs, "dco") {
		t.Errorf("ci-ok: needs %v, want dco among them", ciOK.Needs)
	}
	if len(ciOK.Steps) == 0 || !strings.Contains(ciOK.Steps[0].Run, ".dco.result") {
		t.Errorf("ci-ok: its check does not name dco, so it would hold dco to the code paths filter")
	}
}

// TestForkPRsUnprivileged: fork pull requests run every CI job on
// GitHub-hosted runners with nothing from a maintainer but first-run
// approval (#1299, #1313). So no workflow runs on pull_request_target,
// which hands a fork's code a write token and the secrets, and a workflow
// that runs on pull_request uses no secret, which a fork doesn't get.
// ci.yml's header comment states the rule where a workflow author sees it.
func TestForkPRsUnprivileged(t *testing.T) {
	for _, file := range workflowFiles(t) {
		src := readRepoFile(t, file)
		var doc struct {
			On any `yaml:"on"`
		}
		if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		events := triggers(doc.On)
		if slices.Contains(events, "pull_request_target") {
			t.Errorf("%s: runs on pull_request_target, which gives a fork's code a write token and the secrets", file)
		}
		if slices.Contains(events, "pull_request") && secretRef.MatchString(src) {
			t.Errorf("%s: runs on pull_request and uses a secret, which a fork pull request doesn't get", file)
		}
	}
	var header []string
	for _, line := range strings.Split(readRepoFile(t, ".github/workflows/ci.yml"), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		header = append(header, line)
	}
	h := strings.Join(header, "\n")
	for _, want := range []string{"pull_request_target", "secret", "first-time contributor"} {
		if !strings.Contains(h, want) {
			t.Errorf("ci.yml: header comment does not state the fork pull request rule: no %q", want)
		}
	}
}

// triggers are the events a workflow's on: names, which is one event, a
// list of them, or a map from event to its filters.
func triggers(on any) []string {
	switch v := on.(type) {
	case string:
		return []string{v}
	case []any:
		var s []string
		for _, e := range v {
			if e, ok := e.(string); ok {
				s = append(s, e)
			}
		}
		return s
	case map[string]any:
		return slices.Sorted(maps.Keys(v))
	}
	return nil
}

// TestScorecardPublishable: the Scorecard workflow (#1337) publishes its
// results to api.scorecard.dev, which the README badge reads. The API
// rejects the results unless the workflow keeps to scorecard-action's
// rules: no workflow-level env or defaults, a read-only top-level token,
// and only these Actions in the job, so no local composite action either.
func TestScorecardPublishable(t *testing.T) {
	const file = ".github/workflows/scorecard.yml"
	src := readRepoFile(t, file)
	var doc struct {
		Env      any            `yaml:"env"`
		Defaults any            `yaml:"defaults"`
		On       map[string]any `yaml:"on"`
		Jobs     map[string]struct {
			Steps []struct {
				Uses string         `yaml:"uses"`
				With map[string]any `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	if doc.Env != nil || doc.Defaults != nil {
		t.Errorf("%s: workflow-level env or defaults; scorecard-action won't publish", file)
	}
	for _, event := range []string{"push", "schedule"} {
		if _, ok := doc.On[event]; !ok {
			t.Errorf("%s: does not run on %s", file, event)
		}
	}
	allowed := []string{"actions/checkout", "actions/upload-artifact", "github/codeql-action/upload-sarif", "ossf/scorecard-action", "step-security/harden-runner"}
	published := false
	for name, job := range doc.Jobs {
		for _, step := range job.Steps {
			action, _, _ := strings.Cut(step.Uses, "@")
			if step.Uses != "" && !slices.Contains(allowed, action) {
				t.Errorf("%s: job %s uses %s, which scorecard-action doesn't allow with publish_results", file, name, step.Uses)
			}
			if action == "ossf/scorecard-action" && step.With["publish_results"] == true {
				published = true
			}
		}
	}
	if !published {
		t.Errorf("%s: no ossf/scorecard-action step with publish_results: true", file)
	}
}
