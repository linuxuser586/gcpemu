package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"groundfog.dev/internal/config"
)

const (
	coveragePage = "site/src/content/docs/reference/coverage.md"
	srsPath      = "docs/srs.md"

	beginCoverage = "<!-- BEGIN GENERATED: coverage (just site-docs) -->"
	endCoverage   = "<!-- END GENERATED: coverage -->"
)

// product ties one of the SRS's Products (section 1.2) to its row in the
// Fidelity table (section 10.2), the Services that implement it and its
// page on the site. A Product with no Services is planned.
type product struct {
	srs, fidelity string
	services      []string
	page          string
}

// products is every Product the SRS counts, in its order. The test fails
// when the SRS gains or loses one, or when a Service implements none.
var products = []product{
	{"IAM", "IAM", []string{"iam"}, "iam"},
	{"Cloud DNS", "Cloud DNS", []string{"dns"}, "cloud-dns"},
	{"Artifact Registry", "Artifact Registry", []string{"ar"}, "artifact-registry"},
	{"Cloud Storage", "Cloud Storage", []string{"gcs"}, "cloud-storage"},
	{"Pub/Sub", "Pub/Sub", []string{"pubsub"}, "pubsub"},
	{"Cloud SQL for PostgreSQL", "Cloud SQL", []string{"sql"}, "cloud-sql"},
	{"GKE", "GKE", []string{"gke"}, "gke"},
	{"Application Load Balancer", "ALB", []string{"lb", "certs"}, "load-balancing"},
	{"Cloud CDN", "Cloud CDN", []string{"cdn"}, "cloud-cdn"},
	{"Cloud NAT", "Cloud NAT", []string{"nat"}, "cloud-nat"},
	{"Secret Manager", "Secret Manager", []string{"secrets"}, "secret-manager"},
	{"Cloud Build", "Cloud Build", []string{"build"}, "cloud-build"},
	{"Cloud Run", "Cloud Run", nil, ""},
	{"Compute Engine", "Compute Engine", nil, ""},
}

// supporting are the Services that implement no Product of their own but
// the resources Products share (SRS 1.2).
var supporting = map[string]string{
	"compute": "VPC networks, subnetworks, firewall rules, routes, addresses, routers and NEGs",
}

// coverage is the generated part of the coverage page: the Products with
// their status and Fidelity, then the Delegated APIs.
func coverage(srs []byte) ([]byte, error) {
	scope, err := mdTable(srs, "### 1.2 Scope")
	if err != nil {
		return nil, err
	}
	fid, err := mdTable(srs, "### 10.2 Fidelity by service")
	if err != nil {
		return nil, err
	}
	byFidelity := map[string][]string{}
	for _, r := range fid {
		byFidelity[r[0]] = r
	}
	var names []string
	for _, r := range scope {
		names = append(names, r[0])
	}
	var known []string
	for _, p := range products {
		known = append(known, p.srs)
	}
	if !slices.Equal(names, known) {
		return nil, fmt.Errorf("%s 1.2 lists the Products %q; sitedocs knows %q", srsPath, names, known)
	}
	var b bytes.Buffer
	b.WriteString("| Product | Status | Services | Real | Faithful | Recorded only |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, p := range products {
		f, ok := byFidelity[p.fidelity]
		if !ok || len(f) < 4 {
			return nil, fmt.Errorf("%s 10.2 has no row for %q", srsPath, p.fidelity)
		}
		name, status, ids := p.srs, "Planned", "—"
		if p.page != "" {
			name = fmt.Sprintf("[%s](/guides/products/%s/)", p.srs, p.page)
		}
		if len(p.services) > 0 {
			status = "Implemented"
			var cs []string
			for _, s := range p.services {
				if !slices.Contains(config.AllServices, s) {
					return nil, fmt.Errorf("product %q names the unknown Service %q", p.srs, s)
				}
				cs = append(cs, "`"+s+"`")
			}
			ids = strings.Join(cs, ", ")
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", name, status, ids, f[1], f[2], f[3])
	}
	claimed := map[string]bool{}
	for _, p := range products {
		for _, s := range p.services {
			claimed[s] = true
		}
	}
	for s := range supporting {
		claimed[s] = true
	}
	for _, s := range config.AllServices {
		if !claimed[s] {
			return nil, fmt.Errorf("the Service %q implements no Product sitedocs knows", s)
		}
	}
	b.WriteString("\nSupporting Services, which implement the resources Products share:\n\n")
	for _, s := range sortedKeys(supporting) {
		fmt.Fprintf(&b, "- `%s`: %s\n", s, supporting[s])
	}
	b.WriteString("\n## Delegated APIs\n\n")
	b.WriteString("groundfog doesn't emulate these. The API gateway forwards them to an\n")
	b.WriteString("[External emulator](/guides/running/external-emulators/), and groundfog makes no IAM check for them and\n")
	b.WriteString("claims no Fidelity.\n\n")
	b.WriteString("| API | Status | Managed emulator |\n| --- | --- | --- |\n")
	for _, api := range config.ManagedAPIs {
		fmt.Fprintf(&b, "| `%s` | Delegated | yes (`--external %s=managed`) |\n", api, api)
	}
	b.WriteString("| [`bigquery`](/guides/products/bigquery/) | Partial (delegated) | no |\n")
	return b.Bytes(), nil
}

// mdTable returns the body rows of the first Markdown table after the
// heading line, each as its trimmed cells.
func mdTable(doc []byte, heading string) ([][]string, error) {
	s := string(doc)
	i := strings.Index(s, "\n"+heading+"\n")
	if i < 0 {
		return nil, fmt.Errorf("%s has no %q", srsPath, heading)
	}
	var rows [][]string
	in := false
	for line := range strings.SplitSeq(s[i+len(heading)+2:], "\n") {
		if !strings.HasPrefix(line, "|") {
			if in {
				break
			}
			if strings.HasPrefix(line, "#") {
				break
			}
			continue
		}
		in = true
		cells := strings.Split(strings.Trim(line, "|"), " | ")
		for k := range cells {
			cells[k] = strings.TrimSpace(cells[k])
		}
		rows = append(rows, cells)
	}
	if len(rows) < 3 {
		return nil, fmt.Errorf("%s: no table under %q", srsPath, heading)
	}
	return rows[2:], nil
}

func sortedKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}
