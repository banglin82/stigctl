---
title: Overview & Architecture
description: What stigctl does, how its parts fit together, and which platforms it supports.
---

`stigctl` is an Enterprise Linux STIG lifecycle CLI. [Yip](https://github.com/mudler/yip) and
[Goss](https://github.com/goss-org/goss) are compiled directly into the binary:

- **Yip** provides remediation: "make the host compliant."
- **Goss** provides validation: "what state is the host actually in?"
- The **policy layer** decides applicability and organizational exceptions.
- Results can be exported as **CKLB 1.0** (DISA STIG Viewer 3), JSON, or JUnit XML.

The CLI uses Charmbracelet Fang v2 on top of Cobra.

## Project status

The project is under active development. The RHEL 9 V2R9 baseline contains all 445 rules from
the authoritative DISA release: 440 automated and 5 manual. Its manifest status is
`development`. The DISA XCCDF is downloaded for verification and release workflows rather than
vendored in the repository.

## Architecture

```text
                     versioned baseline
                           |
          +----------------+----------------+
          |                |                |
          v                v                v
      rules.yaml     exceptions.yaml   DISA XCCDF
          |                |                |
          +-------+--------+                |
                  |                         |
                  v                         |
              effective policy              |
                  |                         |
       +----------+-----------+             |
       |                      |             |
       v                      v             |
      Yip                    Goss           |
 remediation              validation        |
       |                      |             |
       +----------+-----------+             |
                  |                         |
                  v                         |
          normalized results <--------------+
                  |
          +-------+--------+
          |       |        |
          v       v        v
        CKLB    JSON     JUnit
```

The XCCDF remains the authoritative source for STIG checklist metadata.

## Platform support

| Capability | Linux | Windows |
|---|---|---|
| `baseline`, `profile`, `exceptions`, `version` | Yes | Yes |
| `scan --inventory` (controller) | Yes | Yes, with a Linux `--remote-binary` |
| Local `scan`, `validate`, `apply` | Yes | No |

Local remediation and validation require Linux because the embedded Yip and Goss engines use
Linux system interfaces. Release builds target Linux `amd64` and `arm64`.

## Runtime dependencies

Host utilities referenced by STIG checks and remediations (for example `systemctl`, `sysctl`,
`dnf`, `sshd`, or `auditctl`) are expected to come from the target operating system. Inventory
scanning additionally uses the system OpenSSH `ssh` and `scp` clients on the controller.

Building from source requires Go 1.27.5. CKLB export also needs the authoritative DISA XCCDF XML
or a [CKLB template](/stigctl/guides/baselines/#import-a-cklb-template).

Next: [install stigctl](/stigctl/getting-started/installation/).
