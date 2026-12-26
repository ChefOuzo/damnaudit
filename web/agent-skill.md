# DamnAudit

## Purpose

DamnAudit is an offline evidence-packaging skill for government teams and contractors. It catalogs local evidence, maps evidence to NIST SP 800-53 controls, identifies review gaps, emits OSCAL Assessment Results JSON, and compares later runs.

## Use when

- A team needs a repeatable, reviewable evidence inventory.
- Evidence must stay on the local machine.
- A compliance review needs explicit control mappings and a gap report.
- A later assessment needs a deterministic diff against the prior run.

## Boundaries

- DamnAudit is a local CLI, not a hosted evidence store.
- It does not upload evidence, call external AI, collect telemetry, or change customer systems.
- The landing page is illustrative; CLI output is the source of truth.

## Repository

https://github.com/ChefOuzo/damnaudit
