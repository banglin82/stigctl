---
title: Remote SSH Inventory Scanning
description: Agentless, parallel STIG scans of Linux hosts from a Linux or Windows controller.
---

`scan --inventory` scans Linux hosts over SSH without `stigctl`, Goss, or baseline content
installed on them. For each host the controller:

1. creates a temporary directory under `/var/tmp`
2. copies the `stigctl` executable and the selected baseline and profiles
3. runs the scan on the target
4. downloads the report(s)
5. removes the temporary directory

Inventory scanning validates only; it does not apply remediation.

## Inventory file

```yaml
version: 1

defaults:
  user: stigscanner
  port: 22
  identity_file: ~/.ssh/stigscanner_ed25519
  known_hosts_file: ~/.ssh/known_hosts
  profile: server
  sudo: true
  connect_timeout: 30s
  scan_timeout: 15m

hosts:
  - name: compute-01
    address: 10.20.30.41
    hostname: compute-01.example.internal
    ip_address: 10.20.30.41

  - name: compute-02
    address: 10.20.30.42
    sudo: false
    role: Member Server
    comments: Scanned by the infrastructure compliance pipeline
```

| Field | In `defaults` | Per host | Notes |
|---|---|---|---|
| `name` | No | Required | Unique; letters, numbers, `.`, `_`, `-`. Used in file names |
| `address` | No | Required | SSH address |
| `user` | Yes | Yes | Required from one of the two |
| `port` | Yes | Yes | Default `22` |
| `identity_file` | Yes | Yes | Private key; `~/` is expanded |
| `known_hosts_file` | Yes | Yes | `~/` is expanded |
| `sudo` | Yes | Yes | Default `false` |
| `profile` | Yes | Yes | Falls back to `--profile` |
| `connect_timeout` | Yes | Yes | Falls back to `--connect-timeout` (`30s`) |
| `scan_timeout` | Yes | Yes | Falls back to `--host-timeout` (none) |
| `hostname`, `ip_address`, `mac_address`, `fqdn` | No | Yes | Target metadata |
| `role` | No | Yes | Default `None` |
| `comments` | No | Yes | CKLB target comments |

Unknown fields are rejected. The flags `--hostname`, `--ip-address`, `--mac-address`, `--fqdn`,
`--role`, `--target-comments`, and `--cklb-template` cannot be combined with `--inventory`.

## Run a scan

```bash
stigctl scan rhel9:v2r9 \
  --inventory inventory.yaml \
  --concurrency 8 \
  --format cklb \
  --output ./results \
  --fail-on-findings
```

`--concurrency` defaults to `4`. `--output` is a directory (default `stigctl-results`) receiving
one file per host, such as `results/compute-01-rhel9-v2r9.cklb`. Formats are `cklb`, `json`, and
`junit`. Reports are still downloaded when `--fail-on-findings` makes a remote scan exit nonzero.

To get CKLB and JUnit without validating twice:

```bash
stigctl scan rhel9:v2r9 \
  --inventory inventory.yaml \
  --format cklb \
  --output ./cklb-results \
  --junit-output ./junit-results \
  --fail-on-findings
```

`--junit-output` cannot be combined with `--format junit`.

For CKLB output, the XCCDF or CKLB template must be in the controller's baseline `source/`
directory; it is shipped to the targets with the baseline.

## SSH and security

- The system `ssh` and `scp` clients are used; select others with `--ssh-binary` and
  `--scp-binary`.
- Authentication is noninteractive (`BatchMode=yes`) using the identity file, SSH agent, or your
  OpenSSH configuration.
- Host-key checking is always on (`StrictHostKeyChecking=yes`). Enroll hosts in `known_hosts`
  before scanning.
- With `sudo: true`, the remote scan is prefixed with `sudo -n --`, so no root SSH login and no
  password prompt. The account must already have noninteractive sudo.

:::danger
The SSH account uploads the executable that sudo then runs, so granting sudo for it is equivalent
to granting root. Do not treat a wildcard sudoers rule for `/var/tmp/stigctl-remote.*` as narrowly
scoped access.
:::

If `sudo: false`, checks that need privileged access may fail. The staged executable must match
the target operating system and CPU architecture.

## Windows controller

A Windows machine can run inventory scans. `--remote-binary` is required and must point to a Linux
`stigctl` executable compatible with the targets:

```powershell
.\bin\stigctl.exe scan rhel9:v2r9 `
  --inventory .\inventory.yaml `
  --remote-binary .\stigctl-linux-amd64 `
  --format cklb `
  --output .\cklb-results `
  --junit-output .\junit-results
```

The controller uses `ssh.exe` and `scp.exe`. On a Linux controller `--remote-binary` is optional
and defaults to the running executable; set it when targets use a different architecture.
