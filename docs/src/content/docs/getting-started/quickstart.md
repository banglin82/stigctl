---
title: Quickstart
description: List a baseline, import the XCCDF, preview and apply remediation, validate, and scan.
---

Run these from the directory containing `stig/` and `profiles/`, or pass
[`--content-root`](/stigctl/getting-started/installation/#content-root). Steps 3–6 run locally on
Linux only; from Windows, use [inventory scanning](/stigctl/guides/remote-inventory/).

## 1. Inspect the content

```bash
stigctl baseline list
stigctl baseline show rhel9:v2r9
stigctl profile list
```

A baseline reference has the form `<product>:<release>`.

## 2. Import the authoritative XCCDF

```bash
stigctl baseline import rhel9:v2r9 U_RHEL_9_V2R9_STIG.zip
stigctl baseline verify rhel9:v2r9
```

`import` also refreshes `rules.yaml` from the XCCDF unless you pass `--sync-rules=false`.

## 3. Preview remediation

```bash
stigctl apply rhel9:v2r9 --profile server --dry-run
```

## 4. Apply remediation

:::caution
`apply` changes the system it runs on. Review the dry run and your exceptions first, and test on a
disposable host. Run it with the privileges the changes require.
:::

```bash
# Prompts for confirmation in an interactive terminal
stigctl apply rhel9:v2r9 --profile server

# Selected rules, no prompt
stigctl apply rhel9:v2r9 --profile server --rules V-257985,V-257992 --yes
```

## 5. Validate

```bash
stigctl validate rhel9:v2r9 --profile server
```

`validate` prints one line per rule and a summary. It exits nonzero when there are failures or
errors (`--fail-on-findings` defaults to `true` here).

## 6. Scan and export

```bash
# STIG Viewer 3 checklist
stigctl scan rhel9:v2r9 --profile server --format cklb --output host-rhel9-v2r9.cklb

# Normalized JSON
stigctl scan rhel9:v2r9 --profile server --format json --output results.json

# CKLB and JUnit from one scan, failing on findings
stigctl scan rhel9:v2r9 \
  --profile server \
  --format cklb \
  --output results.cklb \
  --junit-output results.xml \
  --fail-on-findings
```
