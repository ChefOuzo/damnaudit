# Mapping guide

DamnAudit keeps the starter mapping layer plain, local, and reviewable. A mapping file has a catalog name and a list of rules:

```yaml
catalog: nist-sp-800-53-rev5
rules:
  - name: access-review-tracker
    match: "access-review,access_review"
    controls: [AC-2, AC-3, IA-2]
    reason: "An access review tracker records account and privilege review evidence."
```

`match` is a comma-separated list of case-insensitive substrings checked against each relative evidence path. `controls` is a bracketed, comma-separated list. `reason` is written into the mapping result and Markdown report so a reviewer can see why the link exists.

Baselines use the same simple YAML shape:

```yaml
name: fedramp-moderate
catalog: nist-sp-800-53-rev5
profile: moderate
controls:
  - AC-2
  - AU-12
```

Controls listed in a baseline without a matching evidence rule appear as `missing_controls` in `.damnaudit/mapping.json`, as `not-satisfied` findings in OSCAL, and in the gap report. That is a review queue, not a certification decision.

The parser intentionally supports this project subset rather than claiming full YAML compatibility. Keep values simple, quote strings containing punctuation, and add a fixture plus a test when the format needs to grow.
