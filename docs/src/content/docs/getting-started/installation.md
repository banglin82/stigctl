---
title: Installation
description: Build stigctl from source or install a release archive, and point it at its content.
---

`stigctl` is a single binary, but it reads versioned content from disk: the `stig/` baseline tree
and the `profiles/` directory.

## Build from source

You need Go 1.27.5.

```bash
git clone https://github.com/banglin82/stigctl.git
cd stigctl
make build
./bin/stigctl version
```

`make build` writes `bin/stigctl` and stamps the version, commit, and build date. `VERSION`
defaults to `dev`; override it with `make build VERSION=1.2.3`.

Without `make`:

```bash
go build -o bin/stigctl ./cmd/stigctl
```

On Windows:

```powershell
go build -o bin\stigctl.exe .\cmd\stigctl
.\bin\stigctl.exe baseline list
```

## Release archives

Releases are published on the
[GitHub releases page](https://github.com/banglin82/stigctl/releases) for Linux `amd64` and
`arm64`:

| Asset | Contents |
|---|---|
| `stigctl_<version>_linux_<arch>.tar.gz` | Binary, `stig/`, `profiles/`, `schemas/`, `LICENSE`, `README.md` |
| `stigctl_<version>_linux_<arch>` | Binary only |
| `checksums.txt` | SHA-256 checksums |

```bash
sha256sum --ignore-missing -c checksums.txt
tar -xzf stigctl_<version>_linux_amd64.tar.gz
cd stigctl_<version>_linux_amd64
./stigctl baseline list
```

Use the archive unless you already have the content tree; the bare binary does not include it.

## Content root

By default `stigctl` looks for `stig/` and `profiles/` under the current directory. Use
`--content-root` when they are elsewhere:

```bash
stigctl --content-root /usr/share/stigctl validate rhel9:v2r9
```

## Add the DISA XCCDF

The XCCDF is not vendored. Import it from the official DISA release ZIP before exporting CKLB:

```bash
stigctl baseline import rhel9:v2r9 U_RHEL_9_V2R9_STIG.zip
```

Next: follow the [quickstart](/stigctl/getting-started/quickstart/).
