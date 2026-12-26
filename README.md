# DamnAudit

> Make the required paperwork suck less.

**DamnAudit is a free, offline, open-source evidence packager that turns messy government audit files into reviewable NIST SP 800-53 mappings, gap reports, OSCAL Assessment Results, and precise run diffs.**

It is for the people who already have the Nessus exports, Trivy JSON, spreadsheets, PDFs, logs, and notes—but do not want to upload sensitive evidence to another SaaS tool or turn every assessment into a new workflow.

## Why this exists

The evidence usually exists. The expensive part is making it legible: finding the right files, explaining why each file supports a control, identifying what is still missing, and proving what changed since the last package. DamnAudit creates local artifacts for those steps so a reviewer can inspect the work instead of trusting a mystery score.

## What you get

- ✅ 100% offline and air-gap friendly: no account, API key, cloud dependency, or telemetry
- ✅ SHA-256 fingerprints for every evidence file
- ✅ Explicit, human-reviewable NIST SP 800-53 Rev. 5 mapping rules
- ✅ Starter FedRAMP Moderate-style baseline gap detection
- ✅ OSCAL Assessment Results JSON with findings and observations
- ✅ Deterministic ordering and previous-run change detection
- ✅ One small Go binary under the MIT License

## Quick start

Requires Go 1.27 or newer.

```bash
go run ./cmd/damnaudit version
go run ./cmd/damnaudit init
go run ./cmd/damnaudit all ./examples/sample-evidence --baseline fedramp-moderate --output results
go run ./cmd/damnaudit report --output results/report.md
```

Build a single binary:

```bash
go build -o damnaudit ./cmd/damnaudit
./damnaudit all ./examples/sample-evidence --baseline fedramp-moderate --output results
```

The included fixtures are synthetic and safe to run locally. Start there, then point `ingest` at a controlled evidence directory.

## CLI

```text
damnaudit version
damnaudit init [directory]
damnaudit ingest [path] [--output directory]
damnaudit map [--baseline name] [--config file] [--baseline-file file]
damnaudit oscal [--output directory]
damnaudit diff [--output directory]
damnaudit report [--output directory|file.md]
damnaudit all [path] [--baseline name] [--config file] [--baseline-file file] [--output directory]
```

The default working state is `.damnaudit/`. Generated results belong in `results/`, which is ignored by Git. Mapping rules live in `configs/mappings/`; baseline control lists live in `configs/baselines/`. The supported plain-YAML subset is documented in [`docs/mapping-guide.md`](docs/mapping-guide.md).

## Design principles

1. **Offline first.** Evidence never needs to leave the machine running the command.
2. **Deterministic.** Stable ordering, content fingerprints, and repeatable JSON make diffs useful.
3. **Explicit.** Every control link carries a rule name and rationale a reviewer can challenge.
4. **No new habits.** Start with the files and folders teams already have.
5. **Honest boundaries.** DamnAudit flags evidence gaps; it does not certify compliance or replace reviewer judgment.

## Current status and roadmap

The first end-to-end local path is implemented: ingest, configurable mapping, baseline gaps, OSCAL output, previous-run diff, and Markdown reporting. The landing page is a static product surface with illustrative data; the CLI output is the source of truth.

Next high-value extensions are parser adapters for more scanner/SARIF formats, reviewer-authored mapping packs, stronger OSCAL schema validation, and signed release artifacts. Those should arrive with fixtures and deterministic tests—not opaque heuristics.

## Repository layout

```text
cmd/damnaudit/       CLI entry point
internal/ingest/     file discovery and SHA-256 fingerprints
internal/mapping/    explicit evidence-to-control rules
internal/oscal/      OSCAL Assessment Results output
internal/diff/       evidence and mapping changes between runs
internal/report/     human-readable Markdown output
internal/config/     dependency-free mapping and baseline reader
configs/             baseline and mapping reference files
examples/            synthetic offline demonstrations
docs/                architecture and mapping guidance
web/                 landing page for damnaudit.pages.dev
```

## Landing page locally

```bash
npx http-server web -p 4173
```

Open `http://127.0.0.1:4173/`. It uses only local HTML, CSS, JavaScript, fonts, and SVG assets.

## Contributing

Issues and pull requests are welcome. Keep the offline guarantee sacred, preserve clear reviewer rationale, and add a deterministic fixture plus test for each new parser or mapping rule.

## GitHub and Cloudflare Pages handoff

Project home: [github.com/YOUR_USERNAME/damnaudit](https://github.com/YOUR_USERNAME/damnaudit). Replace `YOUR_USERNAME` after creating the remote repository, then:

```bash
git remote add origin https://github.com/YOUR_USERNAME/damnaudit.git
git add .
git commit -m "Initial DamnAudit project"
git branch -M main
git push -u origin main
```

The Cloudflare Pages step is intentionally owner-approved:

```bash
wrangler.cmd pages project create damnaudit
wrangler.cmd pages deploy web --project-name damnaudit
```

## Release gates

Run the same checks locally and in GitHub Actions before tagging a release:

```bash
make test
make vet
make vuln
node --check web/script.js
```

The static Pages surface ships a same-origin CSP, clickjacking protection, MIME sniffing protection, a restrictive permissions policy, local-only assets, a sitemap, and a custom 404 page. The CLI has no network client, telemetry path, secrets, or hosted runtime.

## License

MIT. See [`LICENSE`](LICENSE).
