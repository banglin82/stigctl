# Authoritative STIG source

Place the official DISA RHEL 9 V2R10 XCCDF XML in this directory (`stigctl baseline import rhel9:v2r10 U_RHEL_9_V2R10_STIG.zip`).

`stigctl scan --format cklb` parses the XCCDF to populate STIG Viewer 3 metadata such as benchmark and rule identifiers, titles, severities, check text, fix text, CCIs, and release information.

The XCCDF is intentionally kept separate from the Yip remediation and Goss validation content.
