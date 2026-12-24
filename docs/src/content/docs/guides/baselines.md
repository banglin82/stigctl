---
title: Baselines & XCCDF Import
description: Baseline layout, import and maintenance commands, and Goss rule identity.
---

## Baseline layout

A baseline such as `rhel9:v2r9` lives in `stig/rhel9/v2r9/`:

```text
stig/rhel9/v2r9/
├── manifest.yaml
├── rules.yaml
├── exceptions.yaml
├── source/
│   ├── <official DISA XCCDF>.xml
│   └── template.cklb        # optional, sanitized STIG Viewer 3 template
├── remediation/             # numbered Yip modules (NN-name.yaml)
└── validation/
    ├── goss.yaml            # includes the numbered Goss modules
    └── NN-name.yaml
```

| File | Purpose |
|---|---|
| `manifest.yaml` | Baseline identity: OS, authority, version, release, identifier, implementation revision, status |
| `rules.yaml` | Per-rule metadata, status, and remediation/validation mappings |
| `exceptions.yaml` | Approved [exceptions](/stigctl/guides/profiles-and-exceptions/) |
| `remediation/`, `validation/` | Yip and Goss engine configuration |

## Split rules into sub-files

`rules.yaml` can hold every rule itself, or include sub-files, for example one per DISA category:

```yaml
# stig/rhel10/v1r3/rules.yaml
schema_version: 1
include:
  - rules/cat1.yaml   # CAT I   (high)
  - rules/cat2.yaml   # CAT II  (medium)
  - rules/cat3.yaml   # CAT III (low)
```

```yaml
# stig/rhel10/v1r3/rules/cat1.yaml
schema_version: 1
rules:
  V-XXXXXX:
    title: Rule title from the XCCDF.
    rule_id: SV-XXXXXXrNNN
    severity: high
    status: automated
    remediation:
      file: remediation/30-ssh.yaml
      step: V-XXXXXX
    validation:
      type: goss
      file: validation/30-ssh.yaml
      resource: command
      test: V-XXXXXX
```

Include paths are relative to the including file and must stay inside the baseline directory; absolute
paths, include cycles, and duplicate V-IDs are errors. `baseline sync` and `baseline import` write each
rule back to `cat1`, `cat2`, or `cat3` according to its severity. Rules that match none of these files
stay in `rules.yaml`. Saving does not support sub-files that include further files.

## Inspect baselines

```bash
stigctl baseline list
stigctl baseline show rhel9:v2r9      # manifest as JSON
stigctl baseline coverage rhel9:v2r9
```

`coverage` reports counts of automated, tailored, manual, and not-applicable rules, the coverage
percentage (automated plus tailored), and remediation mappings per module. For RHEL 9 V2R9 it
reports 445 rules: 440 automated and 5 manual (98.9% coverage).

## Import the DISA XCCDF

```bash
stigctl baseline import rhel9:v2r9 U_RHEL_9_V2R9_STIG.zip
```

The ZIP must contain exactly one `*-xccdf.xml` (or `*_xccdf.xml`) file. `stigctl` extracts it to
`source/`, parses it, checks its version against the manifest, and refreshes `rules.yaml` while
preserving implementation metadata such as remediation and validation mappings. Pass
`--sync-rules=false` to skip the refresh.

## Import a CKLB template

```bash
stigctl baseline import-cklb rhel9:v2r9 RHEL_9_Dev.cklb
```

The checklist must contain exactly one STIG whose ID and version match the manifest. If the XCCDF
is present, the checklist metadata must align with it. It is sanitized before being stored as
`source/template.cklb`: target host data, findings, comments, statuses, and overrides are cleared,
while STIG and rule UUIDs and official checklist metadata are preserved.

When `template.cklb` exists, `scan --format cklb` overlays results onto it. Otherwise the CKLB is
built from the XCCDF. A one-off template can be supplied with `--cklb-template`.

## Sync rules

```bash
stigctl baseline sync rhel9:v2r9
```

Refreshes `rules.yaml` metadata from the XCCDF already in `source/`.

## Verify alignment

```bash
stigctl baseline verify rhel9:v2r9
```

`verify` requires the XCCDF and checks that:

- `exceptions.yaml` is valid and only references rules in `rules.yaml`
- `rules.yaml` and the XCCDF contain the same number of rules
- every automated or tailored rule has a complete validation mapping whose test exists
- every remediation mapping names a step that exists
- the CKLB template, if present, matches the XCCDF

## Goss rule identity

Goss tests should be traceable to the DISA V-ID. Prefer explicit `meta.stig_id` metadata:

```yaml
command:
  ssh-root-login:
    title: "V-XXXXXX - Direct root SSH login must be disabled"
    meta:
      stig_id: V-XXXXXX
    exec: "/usr/sbin/sshd -T | grep '^permitrootlogin '"
    exit-status: 0
    stdout:
      - "permitrootlogin no"
```

All Goss assertions carrying the same `meta.stig_id` are grouped into one normalized STIG rule
result.
