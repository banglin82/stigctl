# Authoritative STIG source

Place the official DISA RHEL 10 V1R3 XCCDF XML in this directory:

```bash
stigctl baseline import rhel10:v1r3 U_RHEL_10_V1R3_STIG.zip
```

`stigctl scan --format cklb` parses the XCCDF to populate STIG Viewer 3 metadata such as benchmark and rule identifiers, titles, severities, check text, fix text, CCIs, and release information.

The XCCDF is intentionally kept separate from the Yip remediation and Goss validation content.
