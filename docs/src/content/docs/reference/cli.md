---
title: CLI Reference
description: Every stigctl command and flag.
---

```text
stigctl [--content-root <dir>] <command> [flags]
```

`<baseline>` is `<product>:<release>`, for example `rhel9:v2r9`.

## Global flags

| Flag | Default | Description |
|---|---|---|
| `--content-root` | `.` | Root directory containing the `stig/` baseline tree (and `profiles/`) |
| `-h`, `--help` | | Help |
| `-v`, `--version` | | Version (root command) |

Fang and Cobra also provide the `help` and `completion` commands.

## Commands

| Command | Purpose | Platform |
|---|---|---|
| `apply <baseline>` | Apply STIG remediation with Yip | Linux |
| `validate <baseline>` | Validate a baseline with Goss | Linux |
| `scan <baseline>` | Validate and export results | Linux; inventory mode also Windows |
| `baseline list` | List available baselines | All |
| `baseline show <baseline>` | Show baseline metadata (JSON) | All |
| `baseline import <baseline> <stig-zip>` | Import the DISA XCCDF from a release ZIP | All |
| `baseline import-cklb <baseline> <cklb-file>` | Import a STIG Viewer 3 CKLB template | All |
| `baseline sync <baseline>` | Refresh `rules.yaml` from the XCCDF | All |
| `baseline verify <baseline>` | Verify XCCDF, rules, and CKLB template alignment | All |
| `baseline coverage <baseline>` | Show implementation coverage | All |
| `profile list` | List profiles | All |
| `profile show <profile>` | Show profile metadata (JSON) | All |
| `exceptions list <baseline>` | List exceptions by scope | All |
| `exceptions show <baseline> <vuln-id>` | Show one exception (JSON) | All |
| `exceptions lint <baseline>` | Validate exceptions | All |
| `version` | Print version, commit, and build date | All |

## apply

| Flag | Default | Description |
|---|---|---|
| `--profile` | `default` | System profile |
| `--ignore-exceptions` | `false` | Apply even when an approved exception applies |
| `--dry-run` | `false` | Print the plan without applying |
| `--rules` | | Apply only the listed V-IDs |
| `-y`, `--yes` | `false` | Apply without confirmation |

## validate

| Flag | Default | Description |
|---|---|---|
| `--profile` | `default` | System profile |
| `--fail-on-findings` | `true` | Exit nonzero on open findings or errors |

## scan

| Flag | Default | Description |
|---|---|---|
| `--profile` | `default` | System profile |
| `--format` | `cklb` | `cklb`, `json`, or `junit` |
| `-o`, `--output` | see below | Output file, or directory with `--inventory` |
| `--junit-output` | | Also write JUnit XML (directory with `--inventory`) |
| `--fail-on-findings` | `false` | Exit nonzero after writing results if there are findings or errors |
| `--inventory` | | YAML SSH inventory |
| `--concurrency` | `4` | Maximum concurrent inventory scans |
| `--remote-binary` | current binary | Executable to stage on targets; required on Windows |
| `--connect-timeout` | `30s` | Fallback SSH connection timeout |
| `--host-timeout` | `0` (none) | Fallback whole-scan timeout per host |
| `--ssh-binary` | `ssh` | SSH client |
| `--scp-binary` | `scp` | SCP client |

The default output is `<hostname>-<product>-<release>.<ext>` for a local scan and the directory
`stigctl-results` for an inventory scan.

Target metadata flags, available for local scans on Linux only:

| Flag | Default | Description |
|---|---|---|
| `--hostname` | local hostname | Target hostname |
| `--ip-address` | | Target IP address |
| `--mac-address` | | Target MAC address |
| `--fqdn` | | Target FQDN |
| `--role` | `None` | STIG Viewer target role |
| `--target-comments` | | CKLB target comments |
| `--cklb-template` | | STIG Viewer 3 CKLB template |

## baseline

| Command | Flag | Default | Description |
|---|---|---|---|
| `import` | `--sync-rules` | `true` | Refresh `rules.yaml` from the imported XCCDF |

`list`, `show`, `import-cklb`, `sync`, `verify`, and `coverage` have no command-specific flags.
See [Baselines & XCCDF Import](/stigctl/guides/baselines/).

## profile

`profile list` and `profile show <profile>` have no command-specific flags.

## exceptions

| Command | Flag | Default | Description |
|---|---|---|---|
| `list` | `--profile` | | Show exceptions that apply to this profile |
| `lint` | `--strict` | `false` | Treat warnings as errors |

See [Profiles & Exceptions](/stigctl/guides/profiles-and-exceptions/).

## version

```bash
stigctl version
# stigctl <version> (commit <sha>, built <date>)
```
