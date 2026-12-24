---
title: Profiles & Exceptions
description: Built-in system profiles and the organizational exception policy.
---

## Profiles

A profile names the role of a system. Exceptions can be scoped to profiles.

| Profile | Name |
|---|---|
| `default` | Default Enterprise Linux profile |
| `server` | Enterprise Linux server |
| `workstation` | Enterprise Linux workstation |
| `hpc-compute` | HPC compute node |
| `kubernetes-control-plane` | Kubernetes control plane |
| `kubernetes-worker` | Kubernetes worker |
| `container-ci` | Rocky Linux 9 CI container |

```bash
stigctl profile list
stigctl profile show server
```

Profile files in `profiles/<id>.yaml` hold only metadata; the `profile.id` must match the file
name:

```yaml
schema_version: 1

profile:
  id: server
  name: Enterprise Linux server
```

`container-ci` is a CI-only profile. The shipped RHEL 9 `exceptions.yaml` marks controls that a
container cannot own (host kernel, hardware, boot process, host firewall, and so on) as not
applicable for it. Do not use it for real hosts.

## Exceptions

Exceptions live outside Goss, in the baseline's `exceptions.yaml`. Goss still measures the
technical state; the policy layer overlays the approved exception afterward.

```yaml
schema_version: 1

exceptions:
  V-XXXXXX:
    status: exception            # or not_applicable

    scope:
      profiles:
        - hpc-compute

    justification:
      reason: "Required for the supported HPC workload."
      impact: "The STIG setting cannot be enabled for this role."
      risk: "Exposure is constrained to the isolated compute environment."

    compensating_controls:
      - "Compute fabric is isolated."
      - "Administrative access is centrally controlled."

    approval:
      ticket: RMF-2026-0042
      owner: platform-security
      approved_by: ISSO
      approved_date: 2026-09-19

    lifecycle:
      created: 2026-09-19
      expires: 2027-03-19
      review_interval_days: 90
```

### Rules

- `status` must be `exception` (approved deviation from an applicable requirement) or
  `not_applicable` (the DISA check text allows N/A for the system's role or architecture).
- `justification.reason` is required.
- `scope` must set at least one of `all: true`, `profiles`, or `hosts`. A match on any of them
  applies the exception; matching is case-insensitive.
- Dates use `YYYY-MM-DD`, `expires` cannot precede `created`, and `review_interval_days` cannot be
  negative.
- An exception stays active through its `expires` date. After that the rule is evaluated normally.

## Inspect and lint

```bash
stigctl exceptions list rhel9:v2r9
stigctl exceptions list rhel9:v2r9 --profile server
stigctl exceptions show rhel9:v2r9 V-XXXXXX
stigctl exceptions lint rhel9:v2r9
stigctl exceptions lint rhel9:v2r9 --strict
```

`list --profile` shows exceptions scoped to all systems or to that profile; host-only scopes are
omitted. `show` prints one exception as JSON.

`lint` fails on invalid fields and references to unknown rules. It warns when
`approval.approved_by` is missing, an exception has expired, or a review is overdue; `--strict`
turns warnings into errors. `apply`, `validate`, and `scan` also fail when `exceptions.yaml` is
invalid.
