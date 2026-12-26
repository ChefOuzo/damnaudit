# DamnAudit design notes

## Pipeline

The CLI keeps each stage small and inspectable:

1. `ingest` walks a directory, ignores the local state directory, and records relative paths, sizes, modified times, extensions, and SHA-256 fingerprints.
2. `map` applies explicit filename and extension rules. Every link includes the rule name and rationale. Unknown files remain visible as unmapped evidence.
3. `oscal` converts the catalog and mapping result into deterministic OSCAL Assessment Results JSON with observations and findings.
4. `diff` compares the current catalog and mappings with the previous run and writes added, removed, and changed entries.
5. `report` writes a readable Markdown summary from the current local state.

The starter intentionally avoids network access, reflection-heavy frameworks, and hidden heuristics. New parser or mapping behavior should arrive with a fixture and a deterministic test.

## State files

```text
.damnaudit/catalog.json       current evidence inventory
.damnaudit/mapping.json       current explicit mappings and gaps
.damnaudit/previous.json      prior run snapshot used by diff
results/assessment-results.json
results/gap-report.md
results/diff.json
```

The current mapping set is a starter, not a complete NIST catalog. It is not a compliance determination and should not be represented as one.

## Release hardening

The landing page is static and self-contained. `web/_headers` applies a same-origin content-security policy, clickjacking protection, MIME sniffing protection, referrer policy, permissions policy, and cross-origin isolation headers on Cloudflare Pages. `robots.txt`, `sitemap.xml`, and `404.html` are part of the deploy directory. CI runs tests, `go vet`, `govulncheck`, and a JavaScript syntax check before release work proceeds.
