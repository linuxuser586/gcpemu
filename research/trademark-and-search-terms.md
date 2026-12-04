# Trademark and search terms for the project name

Research for #1293 (part of the launch-plan map #1292). Facts and trade-offs only;
the naming decision is #1297. Gathered 2026-12-04. Not legal advice.

## 1. What Google's brand rules say

### Google's trademark list

Google's [Trademarks list](https://about.google/brand-resource-center/trademark-list/) calls itself an
"Illustrative, non-exhaustive list of trademarks owned by Google LLC". Relevant entries, verbatim:

| Mark as listed | Listed? |
| --- | --- |
| Google Cloud™ enterprise services | yes |
| Google Cloud Platform™ service | yes |
| **GCP™ infrastructure platform** | yes |
| GKE™ software service | yes |
| Google Cloud Storage™ service | yes |
| Google Compute Engine™ service | yes |
| BigQuery™, Cloud Spanner™, Bigtable™ / Cloud Bigtable™, Firestore™, Firebase™, Anthos™, Eventarc™, Vertex AI™, Gemini™ | yes |
| Cloud SQL, Pub/Sub, gcloud | not listed (the list is non-exhaustive, so absence proves nothing) |

"GCP" is a listed Google trademark in its own right, not just an informal abbreviation.

### Trademark guidelines for proper usage

`about.google/brand-resource-center/rules` now redirects (301) to the Partner Marketing Hub page
[Trademark guidelines for proper usage](https://partnermarketinghub.withgoogle.com/brands/google/trademarks-and-terms/trademark-guidelines-for-proper-usage/).
Rules that bear on a project name, quoted verbatim:

- "Don't incorporate Google Brand Features into your own product names, service names, trademarks, logos, or company names."
- "Don't register Google trademarks as second- or third-level domain names."
- "You may not modify Google Brand Features by hyphenation or combination" … "or by shortening, abbreviating, or creating acronyms from Google Brand Features."
- "Don't display Google Brand Features in any manner that implies a relationship with, affiliation with," … "sponsorship by, or endorsement by Google."
- "Use the generic term for the product following the trademark."
- "Use only Google-approved artwork when using Google's logos."

### Referring to Google products from a third-party product

`about.google/brand-resource-center/guidance/apis` redirects to
[Product co-branding](https://partnermarketinghub.withgoogle.com/brands/google/use-cases/product-co-branding/):

- Plain-text references are the default; acceptable phrasing is that a product "works with", "is
  compatible with" or "integrates with" a Google product. Keep references "relevant and accurate".
- For APIs: "Use specific language that's clear about how the API is used and doesn't overstate the relationship."
- When using Google trademarks, "include a legal line in the footer or other appropriate area of your
  product, website, or other materials" (the Hub has a legal-line generator; form: "[Product] is a
  trademark of Google LLC").
- Don't imply "an endorsement, affiliation, or official partnership with Google"; don't suggest the content originates from Google.

Google's [Workspace Marketplace branding guidelines](https://developers.google.com/workspace/marketplace/terms/branding)
(a sibling program, not Cloud-specific) spell out the same convention more concretely: Google
product names may not be part of "your company name, product name, domain name, or social media
profile", but a compatible product may refer to the Google product "by using the phrases 'for',
'for use with', or 'compatible with' before the trademark" (example: "Productivity tool for Google Chat™").

### Logos and visual identity

[How to show Google's brand](https://partnermarketinghub.withgoogle.com/brands/google/branding-guidelines/how-to-show-googles-brand/):

- "Don't combine your logo with Google's or modify the Google logo in any way."
- Product icons (for example the Cloud product icons) need a Partner Marketing Hub account and an
  approval request; "Make sure your brand is more prominent than Google's product icon."
- "Never use Google's brand colors or brand fonts in your work." "Make it clear that the work is coming from you, not from Google."
- "Don't recreate or modify Google's product UI." (Relevant to the console UI, which is the project's own design.)

### Google's documentation style

The [developer style guide](https://developers.google.com/style/product-names) says to "Use the full
trademarked product name" and "Don't abbreviate product names, except in cases where you're matching a UI label."
This is Google's style for its own docs, not a licence term, but it is a hint for how Google writes
about Products: "Cloud SQL", "Pub/Sub", "Google Kubernetes Engine (GKE)".

### Kubernetes (relevant because of GKE)

Kubernetes and K8s are Linux Foundation marks (CNCF branding defers to the
[LF Trademark Usage guidelines](https://www.linuxfoundation.org/legal/trademark-usage)):
"A trademark should not be used as part of your product name", nor as (part of) a domain name, nor
"combined with any other mark, hyphenated, abbreviated". Correct form: "<your product name> for
<mark>" or "<your product name> compatible with <mark>"; incorrect: "<mark> <your product name>".
The LF list includes "K8s" as a registered mark. An open-source licence grants no trademark rights.

### What this means for the current name (facts, not a decision)

- `gcpemu` = the listed mark **GCP** + "emu". On a plain reading that is "incorporating" a Google mark
  into a product name and "combining" it, which the guidelines say not to do.
- Descriptive text like "an emulator *for* Google Cloud" or "works with gcloud, OpenTofu and the
  Google Cloud client libraries" matches the referential pattern the guidelines allow, provided the
  project states it is not affiliated with Google and carries a trademark legal line.
- The repo has no trademark notice or non-affiliation statement today (no match for
  "trademark"/"affiliat" in any `.md`); the GitHub description reads "Google Cloud Platform Emulator".
- The guidelines are written as instructions to partners and the public; they are not a statute.
  Whether nominative fair use would cover a given name is a legal question these sources do not answer.

## 2. How comparable projects name themselves

GitHub metadata pulled via `gh` on 2026-12-04.

| Project | Name pattern | Stars | Description / notes |
| --- | --- | --- | --- |
| [localstack/localstack](https://github.com/localstack/localstack) | coined name, **no AWS mark** | 65k | "A fully functional local AWS cloud stack"; AWS used only in description |
| [getmoto/moto](https://github.com/getmoto/moto) | coined name, no AWS mark | 8.8k | "mock out tests based on AWS infrastructure" |
| [minio/minio](https://github.com/minio/minio) | coined name | 61k | "S3 compatible object store" (referential "compatible") |
| [fsouza/fake-gcs-server](https://github.com/fsouza/fake-gcs-server) | **abbreviation of a listed mark (GCS)** | 1.5k | "Google Cloud Storage emulator & testing library." |
| [goccy/bigquery-emulator](https://github.com/goccy/bigquery-emulator) | **Product mark + "emulator"** | 1.2k | "BigQuery emulator server implemented in Go" |
| [oittaa/gcp-storage-emulator](https://github.com/oittaa/gcp-storage-emulator) | "gcp" + Product | 203 | "Local emulator for Google Cloud Storage" |
| [aertje/cloud-tasks-emulator](https://github.com/aertje/cloud-tasks-emulator) | Product + "emulator" | 344 | "Google cloud tasks emulator" |
| [floci-io/floci-gcp](https://github.com/floci-io/floci-gcp) (created 2026-05) | coined name + "-gcp" suffix | 593 | "GCP Local Emulator"; site floci.io |
| [slokam-ai/localgcp](https://github.com/slokam-ai/localgcp) (created 2026-04) | "local" + GCP | 98 | "LocalStack for GCP"; domain localgcp.com |
| [qamarudeenm/minisky](https://github.com/qamarudeenm/minisky) (created 2026-04) | coined name | 61 | "High-fidelity Google Cloud Platform (GCP) emulator" |
| [Brilhante29/kiri-gcp](https://github.com/Brilhante29/kiri-gcp) (created 2026-07) | coined + "-gcp" | — | "a single-binary Google Cloud emulator" |
| [cloudburrow/cloudburrow](https://github.com/cloudburrow/cloudburrow) (created 2026-09) | coined name | 2 | "A local Google Cloud emulator" |

Google's own tools: `gcloud beta emulators {bigtable,datastore,firestore,pubsub,spanner}`
([reference](https://docs.cloud.google.com/sdk/gcloud/reference/beta/emulators)), the
[Cloud Spanner emulator](https://github.com/GoogleCloudPlatform/cloud-spanner-emulator), and the
[Firebase Local Emulator Suite](https://firebase.google.com/docs/emulator-suite). Google names them
"<Product> emulator", so that phrase is both Google's own wording and the most-searched term (below).

Observations:

- None of the checked READMEs (LocalStack, floci-gcp, localgcp, fake-gcs-server, bigquery-emulator,
  minio, moto, minisky) contains a trademark or non-affiliation notice.
- The two largest local-cloud projects (LocalStack, MinIO) use coined names and put the vendor
  mark only in the description. Most GCP-side tools put "gcp"/"gcs"/a Product name in the repo name.
- Since April 2026 at least five multi-service "local GCP" emulators have appeared; two of them
  (localgcp, floci-gcp) market themselves directly as "LocalStack for GCP" / "GCP Local Emulator".
- Name collisions for `gcpemu`: none on PyPI, npm or Homebrew (all 404); on GitHub the close names
  are `gcpemulator` (salrashid123, badllama77; Pub/Sub/Datastore proxy containers) and `gcpemulators`.

### Has anyone been asked to rename?

- No public record found of Google asking a GCP emulator or Cloud developer tool (fake-gcs-server,
  bigquery-emulator, gcp-storage-emulator, etc.) to rename. Searched GitHub issues for
  trademark/rename requests mentioning Google/GCP/GCS/BigQuery/Firebase; none relevant.
  Absence of a public record is not evidence that no request was made.
- Google has enforced elsewhere: the Linux distribution Chromixium renamed to Cub Linux in 2016
  after talks with Google's trademark attorney (secondary report:
  [ubunlog](https://en.ubunlog.com/chromixium-changes-name-now-is-cub-linux/)), and
  [ungoogled-chromium #759](https://github.com/ungoogled-software/ungoogled-chromium/issues/759)
  tracks a rename discussion "to protect it legally". Both involve the Chrome/Chromium marks, not Cloud.
- Non-Google precedent for the cost of a forced rename: Hudson → Jenkins (2011, Oracle trademark),
  [InfoQ](https://www.infoq.com/news/2011/01/hudson-jenkins/).

## 3. Search terms people use

Source: Google's public autocomplete endpoint (`suggestqueries.google.com`, `client=firefox`),
queried 2026-12-04. Autocomplete shows what people type, not volumes; no keyword-volume tool was available.

| Seed | Suggestions returned (in order) |
| --- | --- |
| `gcp emulator` | gcp emulator, … github, … docker, … ui, … suite, gcp storage emulator, gcp pubsub emulator, **gcp local emulator**, gcp bigquery emulator, gcp cloud emulators |
| `google cloud emulator` | … docker, google cloud simulator, google cloud storage emulator, google/cloud-sdk emulators, google cloud tasks emulator, google cloud cli emulators, google cloud pubsub emulator |
| `local gcp` / `gcp local` | **gcp localstack** (top for "gcp local"), local gcp emulator, gcp local development |
| `localstack for gcp` | localstack equivalent for gcp, localstack alternative for gcp, localstack but for gcp, is there a localstack for gcp |
| `localstack google cloud` | no relevant completions ("localstack" pairs with "gcp", not "google cloud") |
| per-Product | strong completions for `bigquery emulator` (docker, docker compose, python, testcontainers, ui, github), `spanner emulator`, `firestore emulator`, `pubsub emulator` (ui, docker compose, `PUBSUB_EMULATOR_HOST`), `gcs emulator` (docker, local); weak for `cloud sql emulator` and `gke emulator` (only the seed itself) |

Patterns:

- People search with **"GCP"** far more than "Google Cloud" when they mean the local-emulator need;
  "localstack" pairs with "gcp" ("gcp localstack", "localstack for gcp").
- Per-Product queries are "<Product> emulator", often with "docker", "docker compose",
  "testcontainers", "ui" or the `*_EMULATOR_HOST` variable.
- Cloud SQL and GKE emulators are barely searched as such (there is no Google emulator for them),
  so the terms gcpemu is strongest on have the least existing search demand.

## 4. Trade-offs surfaced for #1297

- **Mark in the name (`gcpemu`, `localgcp`-style)**: matches the top search terms and is
  self-describing; conflicts with the literal text of Google's guidelines ("GCP" is a listed mark;
  no incorporation, combination or abbreviation). Common practice in the GCP ecosystem, with no
  public enforcement found, but a forced rename later would hit images, the Action, Go module path
  and docs (771 files already mention the owner path).
- **Coined name + referential tagline (LocalStack/MinIO pattern)**: conforms to the guidelines and
  the LF Kubernetes rules; needs SEO work to rank for "gcp emulator" / "localstack for gcp"
  (description, topics, docs titles like "X: a local emulator for Google Cloud").
- **Either way**: the guidelines expect a non-affiliation statement and a trademark legal line;
  logos must not use Google logos, product icons (without approval), brand colours or fonts.
- **Crowding**: "localgcp", "floci-gcp", "minisky", "kiri-gcp", "cloudburrow" all launched in 2026
  on the same pitch, so generic names ("local gcp", "gcp emulator") are contested on search pages.
