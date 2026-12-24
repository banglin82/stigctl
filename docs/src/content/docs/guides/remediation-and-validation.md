---
title: Remediation & Validation
description: Apply remediation safely, validate with Goss, and understand result semantics.
---

Local `apply`, `validate`, and `scan` run on Linux only.

## Remediation safety

| Flag | Effect |
|---|---|
| `--dry-run` | Print the effective plan without running Yip |
| `--rules V-...,V-...` | Restrict the plan to the listed V-IDs |
| `--yes`, `-y` | Apply without the confirmation prompt |
| `--ignore-exceptions` | Apply remediation even when an approved exception applies |

```bash
stigctl apply rhel9:v2r9 --profile server --dry-run
stigctl apply rhel9:v2r9 --profile server --rules V-257985,V-257992 --dry-run
```

:::danger
Interactive terminals are asked to confirm. **Non-interactive stdin proceeds without prompting**,
even without `--yes`. Take care in scripts and CI jobs.
:::

By default, steps for rules disabled by the effective policy (an applicable exception, or a rule
that is not automated or tailored) are skipped and reported as
`skipping remediation <V-ID> due to effective policy`.

With `--rules`, each ID must exist in `rules.yaml` and have a remediation mapping. Selected rules
are still subject to policy unless `--ignore-exceptions` is set. Not every validated rule
necessarily has a remediation step.

## Validation

```bash
stigctl validate rhel9:v2r9 --profile server
```

`stigctl` computes which rules are enabled for the profile and hostname, passes them to the
embedded Goss engine as variables, and merges the results with rules and exceptions. It prints
each rule's V-ID, status, and title, followed by a summary:

```text
pass=… fail=… exception=… not_applicable=… manual=… skipped=… error=…
```

`validate` exits nonzero on `fail` or `error` by default; use `--fail-on-findings=false` to report
only. `scan` is the opposite: it succeeds unless you pass `--fail-on-findings`.

Checks that need privileged access may fail when run as an unprivileged user.

## Result semantics

| Internal result | Meaning | CKLB status | JUnit |
|---|---|---|---|
| `pass` | Technical check passed | `not_a_finding` | passed |
| `fail` | Technical check failed | `open` | failure |
| `not_applicable` | Not applicable to this target | `not_applicable` | skipped |
| `exception` | Approved organizational exception | `open`, with exception details | skipped |
| `manual` | Requires manual review | `not_reviewed` | skipped |
| `skipped` | Check was skipped | `not_reviewed` | skipped |
| `error` | Could not be evaluated | `not_reviewed` | error |

The CKLB mapping is intentionally conservative: an exception is **not** a passing technical test.
An automated rule with no Goss result is reported as `error`.
