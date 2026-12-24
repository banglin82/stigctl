---
title: CI Integration & Releases
description: Publish STIG results in CI, use negative controls, and cut releases.
---

## GitLab CI

Keep the JUnit report even when findings fail the job:

```yaml
stig-scan:
  script:
    - ./stigctl scan rhel9:v2r9 --profile server --format junit --output stig-results.xml --fail-on-findings
  artifacts:
    when: always
    reports:
      junit: stig-results.xml
```

## GitHub Actions

Run on a Linux system whose state you want to measure, and upload reports even on failure:

```yaml
- name: STIG scan
  run: |
    ./stigctl scan rhel9:v2r9 \
      --profile server \
      --format junit \
      --output stig-results.xml \
      --fail-on-findings

- name: Upload STIG report
  if: always()
  uses: actions/upload-artifact@v7
  with:
    name: stig-results
    path: stig-results.xml
```

## JUnit mapping

Each STIG rule is a testcase. Open findings are failures, validation errors are errors, and
manual, not-applicable, exception, and skipped rules are marked skipped.

## Negative control testing

A passing scan only means something if a broken system fails it. The project's Rocky Linux 9 CI
job applies remediation in a privileged container, scans with `--fail-on-findings`, then
deliberately introduces one finding (a world-writable directory, `V-257929`) and asserts that:

- the scan exits nonzero
- the CKLB marks `V-257929` `open`, and it is the only open rule
- the JUnit report contains a failure

```bash
mkdir -m 0777 /srv/stigctl-negative
set +e
./stigctl scan rhel9:v2r9 --profile container-ci --format cklb \
  --output negative.cklb --junit-output negative.xml --fail-on-findings
status=$?
set -e
test "$status" -ne 0
grep -q "<failure" negative.xml
rmdir /srv/stigctl-negative
```

## Project CI

The CI workflow uses the Go version from `go.mod` (1.27.5) and covers a Windows controller build,
module tidiness, formatting, `go vet`, tests, `golangci-lint`, Goss configuration rendering,
GoReleaser configuration validation, a CKLB golden comparison against a STIG Viewer 3 export, and
the Rocky Linux 9 apply-and-validate job.

## Releases

Releases are built with [GoReleaser](https://goreleaser.com/), pinned to v2.18.2 in the release
workflow. It runs for tags of the form `vX.Y.Z` (or manually for an existing tag) and publishes
Linux `amd64` and `arm64` archives, bare binaries, and a SHA-512 `checksums.txt`.

```bash
make release-check   # validate the GoReleaser configuration
make snapshot        # local build without publishing
```

Enable immutable releases in **Repository Settings → Releases → Enable release immutability**
before publishing. GitHub then locks each release's tag and assets and generates a release
attestation. Never reuse or move a published release tag.
