---
name: collector-consistency
description: >
  Activate this skill when preparing a PR for any collector, when reviewing
  whether a collector is complete, or when working on documentation that must
  stay synchronized with collector code. Trigger contexts: any discussion of
  metadata.yaml, config_schema.json, stock .conf file, health alerts,
  README.md, or the phrase "all files must be in sync". Also activate when
  running verify-collector or pre-pr commands.
version: 1.0.0
---

# Collector Consistency Skill

You are checking that a **Netdata collector's artifact set is complete and
internally consistent**. Apply every rule in this skill and in the
`references/` files before any PR is opened.

## When This Skill Activates

- Any conversation about opening a PR for a collector
- Running the `/verify-collector` or `/pre-pr` commands
- Adding, renaming, or changing units of metrics
- Changing configuration options in any collector
- Writing or updating `metadata.yaml`, `README.md`, `config_schema.json`, or
  stock `.conf` files

## Core Principle (from CLAUDE.md)

> When working on collectors (especially Go collectors), ALL of the following
> files MUST be kept in sync before creating a PR.

## Required Files

See `references/required-files-checklist.md` for the complete file list with
location and content requirements.

## Sync Rules

See `references/sync-rules.md` for exact cross-file consistency requirements:
which fields must match, what constitutes a blocker, and what to check when
units, metrics, or config options change.

## Quick Reference

| Change | Files to Update |
|--------|----------------|
| Units change in code | `metadata.yaml` (units field) |
| New metrics added | `metadata.yaml` AND `README.md` |
| Config options change | `config_schema.json`, stock `.conf`, `metadata.yaml` (setup), `README.md` |
| Chart renamed | `metadata.yaml` metrics, `health.d/<name>.conf` `on:` field |

## metadata.yaml Is the Primary User Documentation Source

`metadata.yaml` drives the integrations page in the Netdata dashboard and on
netdata.cloud. It must contain:
- Troubleshooting information
- Setup/prerequisites instructions
- All configuration options
- All metric descriptions with correct units

Both `README.md` AND `metadata.yaml` must be kept up to date — they serve
different audiences (developers vs. end users) but must not contradict each other.
